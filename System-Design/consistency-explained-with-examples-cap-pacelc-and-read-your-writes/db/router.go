// Package db sends writes to the primary and reads to a replica, unless the
// replica hasn't replayed the caller's last write yet.
package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Primary *pgxpool.Pool
	Replica *pgxpool.Pool
}

// Write runs fn in a transaction on the primary and returns the WAL
// position after the commit. Keep it in the user's session (a cookie or
// a header) and pass it to Reader on the next request.
func (d *DB) Write(ctx context.Context, fn func(pgx.Tx) error) (string, error) {
	conn, err := d.Primary.Acquire(ctx)
	if err != nil {
		return "", err
	}
	defer conn.Release()

	if err := pgx.BeginFunc(ctx, conn, fn); err != nil {
		return "", err
	}
	var lsn string
	err = conn.QueryRow(ctx, "SELECT pg_current_wal_lsn()::text").Scan(&lsn)
	return lsn, err
}

// Reader returns the replica if it has replayed up to minLSN, otherwise
// the primary. An empty minLSN means the caller wrote nothing recently.
func (d *DB) Reader(ctx context.Context, minLSN string) (*pgxpool.Pool, string, error) {
	if minLSN == "" {
		return d.Replica, "replica", nil
	}
	var caughtUp bool
	err := d.Replica.QueryRow(ctx,
		"SELECT coalesce(pg_last_wal_replay_lsn() >= $1::pg_lsn, false)", minLSN).Scan(&caughtUp)
	if err != nil {
		// Replica unreachable: the primary can always answer.
		return d.Primary, "primary (replica error)", nil
	}
	if caughtUp {
		return d.Replica, "replica", nil
	}
	return d.Primary, "primary", nil
}

// ReplicaLag is how far behind the replica is in time. It is only
// meaningful while the primary is getting writes.
func (d *DB) ReplicaLag(ctx context.Context) (string, error) {
	var lag string
	err := d.Replica.QueryRow(ctx,
		"SELECT coalesce((now() - pg_last_xact_replay_timestamp())::text, 'unknown')").Scan(&lag)
	if err != nil {
		return "", fmt.Errorf("replica lag: %w", err)
	}
	return lag, nil
}
