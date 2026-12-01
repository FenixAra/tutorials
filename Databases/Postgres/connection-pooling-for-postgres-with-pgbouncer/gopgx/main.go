// Runs the same query from 50 goroutines through PgBouncer with pgx's default
// query mode (prepared statements cached per connection).
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	cfg.MaxConns = 50
	if os.Getenv("SIMPLE") == "1" {
		// for PgBouncer older than 1.21, or max_prepared_statements = 0
		cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	var ok, failed atomic.Int64
	var firstErr atomic.Value
	var wg sync.WaitGroup
	for w := 0; w < 50; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				var bal int
				err := pool.QueryRow(ctx,
					`SELECT abalance FROM pgbench_accounts WHERE aid = $1`, w*200+i+1).Scan(&bal)
				if err != nil {
					failed.Add(1)
					firstErr.CompareAndSwap(nil, err.Error())
					continue
				}
				ok.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Printf("mode=%s ok=%d failed=%d\n", cfg.ConnConfig.DefaultQueryExecMode, ok.Load(), failed.Load())
	if e := firstErr.Load(); e != nil {
		fmt.Println("first error:", e)
	}
}
