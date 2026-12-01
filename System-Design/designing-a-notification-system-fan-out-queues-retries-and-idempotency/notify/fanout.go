// Package notify turns one event into per-user, per-channel notifications,
// sends them with retries and parks the ones that keep failing.
package notify

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Event is something that happened, e.g. "order shipped". EventID must be
// stable: the same event published twice must carry the same id.
type Event struct {
	EventID  string
	Template string
	UserIDs  []int64
	Payload  map[string]any
	Channels []string // channels this kind of event may use
}

// FanOut inserts one notification per user and enabled channel. It is a
// single INSERT ... SELECT, so 10,000 users is one statement, and the
// dedupe_key makes a repeat of the same event insert nothing.
func FanOut(ctx context.Context, db *pgxpool.Pool, e Event) (int64, error) {
	payload, err := json.Marshal(e.Payload)
	if err != nil {
		return 0, err
	}
	tag, err := db.Exec(ctx, `
		INSERT INTO notifications (dedupe_key, user_id, channel, address, template, payload)
		SELECT $1 || ':' || uc.user_id || ':' || uc.channel,
		       uc.user_id, uc.channel, uc.address, $2, $3
		FROM user_channels uc
		WHERE uc.user_id = ANY($4) AND uc.channel = ANY($5) AND uc.enabled
		ON CONFLICT (dedupe_key) DO NOTHING`,
		e.EventID, e.Template, payload, e.UserIDs, e.Channels)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
