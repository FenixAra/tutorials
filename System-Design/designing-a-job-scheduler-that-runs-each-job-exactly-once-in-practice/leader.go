package main

import (
	"context"

	"github.com/jackc/pgx/v5"
)

const schedulerLockID = 7001

// TryLead tries to become the single scheduler using a session level
// advisory lock. The lock lives as long as this connection, so the caller
// must keep conn open (and out of any pool) while it is the leader.
func TryLead(ctx context.Context, conn *pgx.Conn) (bool, error) {
	var ok bool
	err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, schedulerLockID).Scan(&ok)
	return ok, err
}
