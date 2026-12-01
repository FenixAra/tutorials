package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// prune deletes links that were never clicked and are older than --older-than.
// It is meant to run as a scheduled one-off task, so it logs one JSON line at
// the end and exits non-zero on any error.
//
//	shorty prune --older-than 2160h --batch 1000 [--dry-run]
func prune(args []string) error {
	fs := flag.NewFlagSet("prune", flag.ContinueOnError)
	olderThan := fs.Duration("older-than", 90*24*time.Hour, "only links created before now minus this")
	batch := fs.Int("batch", 1000, "rows deleted per statement")
	dryRun := fs.Bool("dry-run", false, "count what would be deleted, delete nothing")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *olderThan < 24*time.Hour {
		return fmt.Errorf("--older-than %s is too short, want at least 24h", *olderThan)
	}
	if *batch < 1 {
		return errors.New("--batch must be at least 1")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// A scheduled job should never run forever.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("DATABASE_URL: %w", err)
	}
	defer pool.Close()

	cutoff := time.Now().Add(-*olderThan)
	start := time.Now()

	if *dryRun {
		var n int64
		err := pool.QueryRow(ctx,
			`SELECT count(*) FROM links WHERE clicks = 0 AND created_at < $1`, cutoff).Scan(&n)
		if err != nil {
			return err
		}
		log.Info("prune dry run", "would_delete", n, "cutoff", cutoff)
		return nil
	}

	// Small batches keep each transaction short, so the API never waits
	// long on a lock while the job runs.
	var total int64
	for {
		tag, err := pool.Exec(ctx, `
			DELETE FROM links
			WHERE id IN (
				SELECT id FROM links
				WHERE clicks = 0 AND created_at < $1
				ORDER BY id
				LIMIT $2
			)`, cutoff, *batch)
		if err != nil {
			return fmt.Errorf("prune after %d rows: %w", total, err)
		}
		total += tag.RowsAffected()
		if tag.RowsAffected() < int64(*batch) {
			break
		}
	}
	log.Info("prune done", "deleted", total, "cutoff", cutoff, "took", time.Since(start).String())
	return nil
}
