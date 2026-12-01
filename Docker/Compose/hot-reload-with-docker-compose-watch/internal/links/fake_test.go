package links

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/fenixara/shorty/internal/db"
)

// memStore is an in-memory Store for unit tests.
type memStore struct {
	mu    sync.Mutex
	links map[string]db.Link
	gets  int
}

func newMemStore() *memStore { return &memStore{links: map[string]db.Link{}} }

func (m *memStore) CreateLink(_ context.Context, p db.CreateLinkParams) (db.Link, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.links[p.Code]; ok {
		return db.Link{}, pgx.ErrNoRows
	}
	l := db.Link{ID: int64(len(m.links) + 1), Code: p.Code, URL: p.URL, CreatedAt: time.Now()}
	m.links[p.Code] = l
	return l, nil
}

func (m *memStore) GetLinkByCode(_ context.Context, code string) (db.Link, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gets++
	l, ok := m.links[code]
	if !ok {
		return db.Link{}, pgx.ErrNoRows
	}
	return l, nil
}

func (m *memStore) DeleteLink(_ context.Context, code string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.links[code]; !ok {
		return 0, nil
	}
	delete(m.links, code)
	return 1, nil
}

// memCache is an in-memory cache.Cache; set failGet to simulate Redis being down.
type memCache struct {
	mu      sync.Mutex
	m       map[string]string
	failGet bool
}

func newMemCache() *memCache { return &memCache{m: map[string]string{}} }

func (c *memCache) Get(_ context.Context, code string) (string, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failGet {
		return "", false, errors.New("redis: connection refused")
	}
	u, ok := c.m[code]
	return u, ok, nil
}

func (c *memCache) Set(_ context.Context, code, url string, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[code] = url
	return nil
}

func (c *memCache) Delete(_ context.Context, code string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.m, code)
	return nil
}

func (c *memCache) Ping(context.Context) error { return nil }

// memSink records flushed clicks; set fail to make the next AddClicks fail.
type memSink struct {
	mu     sync.Mutex
	totals map[string]int64
	fail   bool
}

func (s *memSink) AddClicks(_ context.Context, counts map[string]int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail {
		s.fail = false
		return errors.New("db down")
	}
	if s.totals == nil {
		s.totals = map[string]int64{}
	}
	for k, v := range counts {
		s.totals[k] += v
	}
	return nil
}
