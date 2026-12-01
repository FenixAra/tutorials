package outbox

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// HandleOrderPlaced gives loyalty points for an order. The queue may deliver
// the same message twice, so the message id is recorded in the same
// transaction as the side effect. A second delivery changes nothing.
func HandleOrderPlaced(ctx context.Context, db *pgxpool.Pool, e Event) (applied bool, err error) {
	var p struct {
		CustomerID int64 `json:"customer_id"`
		TotalPaise int64 `json:"total_paise"`
	}
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return false, err
	}
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`INSERT INTO processed_messages (message_id) VALUES ($1) ON CONFLICT DO NOTHING`, e.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil // seen before
		}
		applied = true
		_, err = tx.Exec(ctx, `
			INSERT INTO loyalty_points (customer_id, points) VALUES ($1, $2)
			ON CONFLICT (customer_id) DO UPDATE SET points = loyalty_points.points + EXCLUDED.points`,
			p.CustomerID, p.TotalPaise/10000) // 1 point per 100 rupees
		return err
	})
	return applied, err
}
