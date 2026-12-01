package main

import (
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

func main() {
	demo := flag.String("demo", "replicas", "replicas | downtime | crash | leader")
	flag.Parse()

	ctx := context.Background()
	dsn := os.Getenv("DATABASE_URL")
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Exec(ctx, schema); err != nil {
		log.Fatal(err)
	}
	if _, err := db.Exec(ctx, `TRUNCATE daily_reports, job_runs, schedules`); err != nil {
		log.Fatal(err)
	}

	switch *demo {
	case "replicas":
		replicas(ctx, db)
	case "downtime":
		downtime(ctx, db)
	case "crash":
		crash(ctx, db)
	case "leader":
		leader(ctx, dsn)
	default:
		log.Fatalf("unknown demo %q", *demo)
	}
}

// replicas runs three scheduler instances against one database for a few
// seconds, with a job that is due every second.
func replicas(ctx context.Context, db *pgxpool.Pool) {
	must(db.Exec(ctx, `INSERT INTO schedules (name, every, next_run_at)
		VALUES ('report', '1 second', date_trunc('second', now()) + interval '1 second')`))

	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		name := fmt.Sprintf("instance-%d", i)
		wg.Go(func() { loop(ctx, db, name) })
	}
	wg.Wait()

	var runs, slots, reports, extraAttempts int
	must0(db.QueryRow(context.Background(), `
		SELECT count(*), count(DISTINCT scheduled_for),
		       (SELECT count(*) FROM daily_reports),
		       coalesce(sum(attempts - 1), 0)
		FROM job_runs WHERE status = 'done'`).Scan(&runs, &slots, &reports, &extraAttempts))
	fmt.Printf("done runs=%d distinct slots=%d reports=%d retries=%d\n", runs, slots, reports, extraAttempts)

	rows, _ := db.Query(context.Background(),
		`SELECT created_by, count(*) FROM daily_reports GROUP BY 1 ORDER BY 1`)
	for rows.Next() {
		var by string
		var n int
		must0(rows.Scan(&by, &n))
		fmt.Printf("  %s ran %d\n", by, n)
	}
}

func loop(ctx context.Context, db *pgxpool.Pool, worker string) {
	t := time.NewTicker(200 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if _, err := Tick(ctx, db); err != nil && ctx.Err() == nil {
			log.Printf("%s tick: %v", worker, err)
		}
		for {
			r, err := Claim(ctx, db, worker, 30*time.Second)
			if err != nil {
				if !errors.Is(err, ErrNoRun) && ctx.Err() == nil {
					log.Printf("%s claim: %v", worker, err)
				}
				break
			}
			if err := Execute(ctx, db, worker, r); err != nil && ctx.Err() == nil {
				log.Printf("%s run %d: %v", worker, r.ID, err)
			}
		}
	}
}

// downtime pretends every instance was down for 55 seconds and shows what
// each catch-up policy does with the missed slots.
func downtime(ctx context.Context, db *pgxpool.Pool) {
	must(db.Exec(ctx, `INSERT INTO schedules (name, every, next_run_at, catch_up) VALUES
		('sync-prices',  '10 seconds', now() - interval '55 seconds', 'all'),
		('send-digest',  '10 seconds', now() - interval '55 seconds', 'latest')`))

	n, err := Tick(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("tick created %d runs\n", n)

	rows, _ := db.Query(ctx, `SELECT name, count(*) FROM job_runs GROUP BY 1 ORDER BY 1`)
	for rows.Next() {
		var name string
		var c int
		must0(rows.Scan(&name, &c))
		fmt.Printf("  %-12s %d runs\n", name, c)
	}
	n, _ = Tick(ctx, db)
	fmt.Printf("second tick created %d runs\n", n)
}

// crash shows a worker that stalls past its lease. Another worker takes the
// run over, and the stalled one is refused when it tries to finish.
func crash(ctx context.Context, db *pgxpool.Pool) {
	must(db.Exec(ctx, `INSERT INTO schedules (name, every, next_run_at)
		VALUES ('report', '1 hour', now())`))
	_, err := Tick(ctx, db)
	must0(err)

	slow, err := Claim(ctx, db, "worker-a", 1*time.Second)
	must0(err)
	fmt.Printf("worker-a claimed run %d attempt %d, then stalls\n", slow.ID, slow.Attempt)

	if _, err := Claim(ctx, db, "worker-b", time.Second); errors.Is(err, ErrNoRun) {
		fmt.Println("worker-b: nothing to claim while worker-a holds the lease")
	}

	time.Sleep(1500 * time.Millisecond)

	r, err := Claim(ctx, db, "worker-b", 30*time.Second)
	must0(err)
	fmt.Printf("worker-b claimed run %d attempt %d after the lease expired\n", r.ID, r.Attempt)
	must0(Execute(ctx, db, "worker-b", r))
	fmt.Println("worker-b finished")

	err = Execute(ctx, db, "worker-a", slow)
	fmt.Printf("worker-a wakes up and tries to finish: %v\n", err)

	var by string
	var n int
	must0(db.QueryRow(ctx, `SELECT min(created_by), count(*) FROM daily_reports`).Scan(&by, &n))
	fmt.Printf("reports=%d written by %s\n", n, by)
}

// leader shows the other approach: one elected scheduler.
func leader(ctx context.Context, dsn string) {
	a, err := pgx.Connect(ctx, dsn)
	must0(err)
	b, err := pgx.Connect(ctx, dsn)
	must0(err)
	defer b.Close(ctx)

	okA, _ := TryLead(ctx, a)
	okB, _ := TryLead(ctx, b)
	fmt.Printf("a leader=%v b leader=%v\n", okA, okB)

	a.Close(ctx) // instance a dies, its session ends, the lock is released
	okB, _ = TryLead(ctx, b)
	fmt.Printf("after a disconnects: b leader=%v\n", okB)
}

func must(_ any, err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func must0(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
