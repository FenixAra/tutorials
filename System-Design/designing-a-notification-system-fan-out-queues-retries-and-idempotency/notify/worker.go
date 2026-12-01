package notify

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Notification struct {
	ID       string
	UserID   int64
	Channel  string
	Address  string
	Template string
	Payload  []byte
	Attempts int
}

// Sender delivers one notification. Implementations pass n.ID to the
// provider as an idempotency key where the provider supports one.
type Sender interface {
	Send(ctx context.Context, n Notification) error
}

// ErrPermanent marks failures a retry cannot fix: bad address,
// unsubscribed, number not reachable by SMS. Wrap it with fmt.Errorf("%w").
var ErrPermanent = errors.New("permanent failure")

type Worker struct {
	DB          *pgxpool.Pool
	Channel     string
	Sender      Sender
	MaxAttempts int           // after this many, the row goes to 'dead'
	BaseDelay   time.Duration // first retry waits about this long
	MaxDelay    time.Duration
}

// Backoff is exponential with full jitter: a random wait between 0 and
// base * 2^attempt, capped. The jitter stops retries of a failed batch
// from all hitting the provider in the same second again.
func (w *Worker) Backoff(attempt int) time.Duration {
	d := w.BaseDelay << min(attempt, 20)
	if d <= 0 || d > w.MaxDelay {
		d = w.MaxDelay
	}
	return time.Duration(rand.Int64N(int64(d)) + 1)
}

// RunOnce claims up to limit due notifications, sends them and records
// the outcome. Rows are claimed with SKIP LOCKED, so many workers can run.
func (w *Worker) RunOnce(ctx context.Context, limit int) (int, error) {
	done := 0
	err := pgx.BeginFunc(ctx, w.DB, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id::text, user_id, channel, address, template, payload, attempts
			FROM notifications
			WHERE status = 'pending' AND channel = $1 AND next_attempt_at <= now()
			ORDER BY next_attempt_at
			LIMIT $2
			FOR UPDATE SKIP LOCKED`, w.Channel, limit)
		if err != nil {
			return err
		}
		batch, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Notification])
		if err != nil {
			return err
		}
		for _, n := range batch {
			sendErr := w.Sender.Send(ctx, n)
			if err := w.record(ctx, tx, n, sendErr); err != nil {
				return err
			}
			done++
		}
		return nil
	})
	return done, err
}

func (w *Worker) record(ctx context.Context, tx pgx.Tx, n Notification, sendErr error) error {
	attempts := n.Attempts + 1
	switch {
	case sendErr == nil:
		_, err := tx.Exec(ctx, `UPDATE notifications
			SET status = 'sent', attempts = $2, sent_at = now(), last_error = NULL
			WHERE id = $1`, n.ID, attempts)
		return err
	case errors.Is(sendErr, ErrPermanent) || attempts >= w.MaxAttempts:
		// Dead letter: kept in the same table, visible and replayable.
		_, err := tx.Exec(ctx, `UPDATE notifications
			SET status = 'dead', attempts = $2, last_error = $3
			WHERE id = $1`, n.ID, attempts, sendErr.Error())
		return err
	default:
		_, err := tx.Exec(ctx, `UPDATE notifications
			SET attempts = $2, last_error = $3,
			    next_attempt_at = now() + $4 * interval '1 microsecond'
			WHERE id = $1`, n.ID, attempts, sendErr.Error(), w.Backoff(attempts).Microseconds())
		return err
	}
}
