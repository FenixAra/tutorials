package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// dueSlots returns the slots to turn into runs and the new next_run_at.
// "all" runs every missed slot, "latest" only the most recent one.
func dueSlots(next time.Time, every time.Duration, now time.Time, policy string) ([]time.Time, time.Time) {
	var slots []time.Time
	for !next.After(now) {
		slots = append(slots, next)
		next = next.Add(every)
	}
	if policy == "latest" && len(slots) > 1 {
		slots = slots[len(slots)-1:]
	}
	return slots, next
}

// Tick turns due schedule slots into job_runs rows. Every instance can call
// it; SKIP LOCKED keeps them out of each other's way and the unique key on
// (name, scheduled_for) stops a slot being inserted twice.
func Tick(ctx context.Context, db *pgxpool.Pool) (int, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT name, extract(epoch FROM every)::float8, next_run_at, catch_up, now()
		FROM schedules
		WHERE next_run_at <= now()
		FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return 0, err
	}
	type due struct {
		name, policy string
		every        time.Duration
		next, now    time.Time
	}
	var all []due
	for rows.Next() {
		var d due
		var secs float64
		if err := rows.Scan(&d.name, &secs, &d.next, &d.policy, &d.now); err != nil {
			return 0, err
		}
		d.every = time.Duration(secs * float64(time.Second))
		all = append(all, d)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	created := 0
	for _, d := range all {
		slots, newNext := dueSlots(d.next, d.every, d.now, d.policy)
		for _, s := range slots {
			tag, err := tx.Exec(ctx, `
				INSERT INTO job_runs (name, scheduled_for) VALUES ($1, $2)
				ON CONFLICT (name, scheduled_for) DO NOTHING`, d.name, s)
			if err != nil {
				return 0, err
			}
			created += int(tag.RowsAffected())
		}
		if _, err := tx.Exec(ctx,
			`UPDATE schedules SET next_run_at = $2 WHERE name = $1`, d.name, newNext); err != nil {
			return 0, err
		}
	}
	return created, tx.Commit(ctx)
}

type Run struct {
	ID           int64
	Name         string
	ScheduledFor time.Time
	Attempt      int // doubles as the fencing token for this claim
}

var ErrNoRun = errors.New("no run to claim")

// Claim takes one pending run, or a running one whose lease has expired
// (its worker probably died). The lease is how long we trust a worker.
func Claim(ctx context.Context, db *pgxpool.Pool, worker string, lease time.Duration) (Run, error) {
	var r Run
	err := db.QueryRow(ctx, `
		UPDATE job_runs
		SET status = 'running',
		    attempts = attempts + 1,
		    locked_by = $1,
		    locked_until = now() + make_interval(secs => $2)
		WHERE id = (
			SELECT id FROM job_runs
			WHERE scheduled_for <= now()
			  AND (status = 'pending'
			       OR (status = 'running' AND locked_until < now()))
			ORDER BY scheduled_for
			LIMIT 1
			FOR UPDATE SKIP LOCKED)
		RETURNING id, name, scheduled_for, attempts`,
		worker, lease.Seconds()).Scan(&r.ID, &r.Name, &r.ScheduledFor, &r.Attempt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNoRun
	}
	return r, err
}

var ErrLostLease = errors.New("lease lost, another worker owns this run now")

// Execute does the job's work and marks the run done in one transaction.
// The UPDATE only matches if our attempt number is still the current one,
// so a worker that comes back after its lease expired cannot finish a run
// that someone else has taken over.
func Execute(ctx context.Context, db *pgxpool.Pool, worker string, r Run) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// The job itself. The run key is the idempotency key: a second attempt
	// at the same slot is a no-op.
	runKey := fmt.Sprintf("%s@%s", r.Name, r.ScheduledFor.UTC().Format(time.RFC3339))
	if _, err := tx.Exec(ctx, `
		INSERT INTO daily_reports (run_key, created_by) VALUES ($1, $2)
		ON CONFLICT (run_key) DO NOTHING`, runKey, worker); err != nil {
		return err
	}

	tag, err := tx.Exec(ctx, `
		UPDATE job_runs SET status = 'done', finished_at = now()
		WHERE id = $1 AND status = 'running' AND attempts = $2`, r.ID, r.Attempt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLostLease // rollback undoes the report insert too
	}
	return tx.Commit(ctx)
}
