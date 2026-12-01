package links

import (
	"context"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/fenixara/shorty/internal/db"
)

// ClickSink stores a batch of click counts.
type ClickSink interface {
	AddClicks(ctx context.Context, counts map[string]int64) error
}

// ClickCounter adds up clicks in memory and writes them in batches,
// so a redirect never waits on an UPDATE.
type ClickCounter struct {
	mu      sync.Mutex
	pending map[string]int64
	sink    ClickSink
	log     *slog.Logger
}

func NewClickCounter(sink ClickSink, log *slog.Logger) *ClickCounter {
	return &ClickCounter{pending: map[string]int64{}, sink: sink, log: log}
}

func (c *ClickCounter) Inc(code string) {
	c.mu.Lock()
	c.pending[code]++
	c.mu.Unlock()
}

// Flush writes the pending counts. On error they are put back for the next try.
func (c *ClickCounter) Flush(ctx context.Context) error {
	c.mu.Lock()
	batch := c.pending
	c.pending = map[string]int64{}
	c.mu.Unlock()
	if len(batch) == 0 {
		return nil
	}
	if err := c.sink.AddClicks(ctx, batch); err != nil {
		c.mu.Lock()
		for code, n := range batch {
			c.pending[code] += n
		}
		c.mu.Unlock()
		return err
	}
	return nil
}

// Run flushes every interval until ctx is cancelled, then flushes one last time.
func (c *ClickCounter) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			if err := c.Flush(ctx); err != nil {
				c.log.Error("click flush failed", "err", err)
			}
		case <-ctx.Done():
			final, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if err := c.Flush(final); err != nil {
				c.log.Error("final click flush failed", "err", err)
			}
			cancel()
			return
		}
	}
}

// PGClickSink writes click counts to Postgres in one transaction.
type PGClickSink struct {
	pool *pgxpool.Pool
}

func NewPGClickSink(pool *pgxpool.Pool) *PGClickSink { return &PGClickSink{pool: pool} }

func (p *PGClickSink) AddClicks(ctx context.Context, counts map[string]int64) error {
	// Sorted codes mean two shorty instances always lock rows in the same order,
	// so their flushes cannot deadlock each other.
	codes := make([]string, 0, len(counts))
	for code := range counts {
		codes = append(codes, code)
	}
	slices.Sort(codes)

	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		for _, code := range codes {
			if err := q.AddClicks(ctx, db.AddClicksParams{Code: code, Delta: counts[code]}); err != nil {
				return err
			}
		}
		return nil
	})
}
