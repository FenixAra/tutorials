// Package outbox writes events in the same transaction as the business
// change, and a relay moves them to a queue afterwards.
package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Event struct {
	ID          string          `json:"id"`
	AggregateID string          `json:"aggregate_id"`
	Type        string          `json:"type"`
	Payload     json.RawMessage `json:"payload"`
}

// Add inserts an event using the caller's transaction. If the transaction
// rolls back, the event is gone too. That is the whole point.
func Add(ctx context.Context, tx pgx.Tx, aggregateID, eventType string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO outbox (aggregate_id, event_type, payload) VALUES ($1, $2, $3)`,
		aggregateID, eventType, b)
	return err
}

// PlaceOrder is the business code: an order row and its event, one commit.
func PlaceOrder(ctx context.Context, db *pgxpool.Pool, customerID, totalPaise int64) (int64, error) {
	var orderID int64
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO orders (customer_id, total_paise) VALUES ($1, $2) RETURNING id`,
			customerID, totalPaise).Scan(&orderID); err != nil {
			return err
		}
		return Add(ctx, tx, fmt.Sprint(orderID), "order.placed", map[string]int64{
			"order_id": orderID, "customer_id": customerID, "total_paise": totalPaise,
		})
	})
	return orderID, err
}

// Publisher sends a batch to a queue. It must return an error if any
// message in the batch was not accepted.
type Publisher interface {
	Publish(ctx context.Context, events []Event) error
}

// RelayOnce publishes up to limit unpublished events and marks them. Rows
// are locked with SKIP LOCKED, so several relays can run side by side
// without sending the same row at the same time.
func RelayOnce(ctx context.Context, db *pgxpool.Pool, pub Publisher, limit int) (int, error) {
	n := 0
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id::text, aggregate_id, event_type, payload
			FROM outbox
			WHERE published_at IS NULL
			ORDER BY outbox.id -- not "id": that would sort by the ::text column above
			LIMIT $1
			FOR UPDATE SKIP LOCKED`, limit)
		if err != nil {
			return err
		}
		events, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Event, error) {
			var e Event
			err := r.Scan(&e.ID, &e.AggregateID, &e.Type, &e.Payload)
			return e, err
		})
		if err != nil || len(events) == 0 {
			return err
		}

		// If this fails, the transaction rolls back and the rows stay
		// unpublished. If it succeeds but the UPDATE or COMMIT below fails,
		// the events go out again next time: at-least-once.
		if err := pub.Publish(ctx, events); err != nil {
			return fmt.Errorf("publish: %w", err)
		}

		ids := make([]string, len(events))
		for i, e := range events {
			ids[i] = e.ID
		}
		_, err = tx.Exec(ctx,
			`UPDATE outbox SET published_at = now() WHERE id = ANY($1::uuid[])`, ids)
		n = len(events)
		return err
	})
	return n, err
}

// Run loops RelayOnce until ctx is cancelled. It polls quickly while there
// is a backlog and slows down when the outbox is empty.
func Run(ctx context.Context, db *pgxpool.Pool, pub Publisher) error {
	for {
		n, err := RelayOnce(ctx, db, pub, 100)
		if err != nil && ctx.Err() == nil {
			fmt.Println("relay:", err)
		}
		wait := 0 * time.Millisecond
		if n == 0 || err != nil {
			wait = 500 * time.Millisecond
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}
