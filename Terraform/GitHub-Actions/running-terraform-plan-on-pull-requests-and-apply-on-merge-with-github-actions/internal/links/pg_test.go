package links

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/fenixara/shorty/internal/db"
	"github.com/fenixara/shorty/migrations"
)

// TestPostgres runs against a real database. It is skipped unless
// SHORTY_TEST_DATABASE_URL is set, for example with the compose stack up:
//
//	SHORTY_TEST_DATABASE_URL=postgres://shorty:shorty@localhost:5432/shorty?sslmode=disable go test ./...
func TestPostgres(t *testing.T) {
	dsn := os.Getenv("SHORTY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("SHORTY_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()

	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	p, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatal(err)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	q := db.New(pool)
	svc := NewService(q, nil, time.Hour, nil, quiet)
	code := "pgtest-" + time.Now().Format("150405.000000")[7:]
	t.Cleanup(func() { _, _ = q.DeleteLink(ctx, code) })

	if _, err := svc.Create(ctx, "https://go.dev/", code); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(ctx, "https://go.dev/", code); !errors.Is(err, ErrCodeTaken) {
		t.Fatalf("second insert: got %v, want ErrCodeTaken", err)
	}

	// Two flushers at once, like two shorty containers, must not deadlock or lose counts.
	sink := NewPGClickSink(pool)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 10 {
				if err := sink.AddClicks(ctx, map[string]int64{code: 1}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()

	l, err := svc.Get(ctx, code)
	if err != nil {
		t.Fatal(err)
	}
	if l.Clicks != 20 {
		t.Errorf("clicks = %d, want 20", l.Clicks)
	}
}
