// Two goroutines try to add a link for the same owner at the same time.
// The plan limit is 3 links. Under SERIALIZABLE one of them gets SQLSTATE
// 40001 and retries; on the retry it sees the limit is reached.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errLimit = errors.New("link limit reached")

// withSerializableRetry runs fn in a SERIALIZABLE transaction and retries it
// when Postgres reports a serialization failure (40001) or deadlock (40P01).
func withSerializableRetry(ctx context.Context, pool *pgxpool.Pool, name string, fn func(pgx.Tx) error) error {
	for attempt := 1; attempt <= 5; attempt++ {
		err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.Serializable}, fn)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && (pgErr.Code == "40001" || pgErr.Code == "40P01") {
			log.Printf("%s: attempt %d: %s (%s), retrying", name, attempt, pgErr.Message, pgErr.Code)
			time.Sleep(time.Duration(attempt*20) * time.Millisecond)
			continue
		}
		return err
	}
	return fmt.Errorf("%s: gave up after 5 attempts", name)
}

func addLink(ctx context.Context, pool *pgxpool.Pool, name string, owner int64, code string, ready *sync.WaitGroup, once *sync.Once) error {
	return withSerializableRetry(ctx, pool, name, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM links_t WHERE owner_id = $1`, owner).Scan(&n); err != nil {
			return err
		}
		// line both goroutines up after their first read, only on the first attempt
		once.Do(func() { ready.Done(); ready.Wait() })
		if n >= 3 {
			return errLimit
		}
		_, err := tx.Exec(ctx, `INSERT INTO links_t (owner_id, code) VALUES ($1, $2)`, owner, code)
		return err
	})
}

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	var ready, done sync.WaitGroup
	ready.Add(2)
	for _, c := range []string{"a3", "b3"} {
		done.Add(1)
		go func() {
			defer done.Done()
			var once sync.Once
			err := addLink(ctx, pool, "worker-"+c, 7, c, &ready, &once)
			log.Printf("worker-%s: result: %v", c, err)
		}()
	}
	done.Wait()

	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM links_t WHERE owner_id = 7`).Scan(&n); err != nil {
		log.Fatal(err)
	}
	log.Printf("owner 7 has %d links", n)
}
