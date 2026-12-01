// Package links is shorty's business logic: create, resolve and delete short links.
package links

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/fenixara/shorty/internal/cache"
	"github.com/fenixara/shorty/internal/db"
	"github.com/fenixara/shorty/internal/shortcode"
)

var (
	ErrNotFound   = errors.New("link not found")
	ErrCodeTaken  = errors.New("code already taken")
	ErrInvalidURL = errors.New("url must be an absolute http or https URL of at most 2048 characters")
)

// Store is the part of the sqlc Querier the service needs.
type Store interface {
	CreateLink(ctx context.Context, arg db.CreateLinkParams) (db.Link, error)
	GetLinkByCode(ctx context.Context, code string) (db.Link, error)
	DeleteLink(ctx context.Context, code string) (int64, error)
}

// Service ties Postgres, the Redis cache and the click counter together.
type Service struct {
	store    Store
	cache    cache.Cache
	cacheTTL time.Duration
	clicks   *ClickCounter
	log      *slog.Logger
}

func NewService(store Store, c cache.Cache, cacheTTL time.Duration, clicks *ClickCounter, log *slog.Logger) *Service {
	if c == nil {
		c = cache.Nop{}
	}
	return &Service{store: store, cache: c, cacheTTL: cacheTTL, clicks: clicks, log: log}
}

// maxAttempts is how many random codes we try before giving up.
// With 62^7 codes a collision is rare; three tries is plenty.
const maxAttempts = 3

// Create stores a new link. An empty code means "pick a random one".
func (s *Service) Create(ctx context.Context, rawURL, code string) (db.Link, error) {
	if err := checkURL(rawURL); err != nil {
		return db.Link{}, err
	}
	if code != "" {
		if err := shortcode.Validate(code); err != nil {
			return db.Link{}, err
		}
		l, err := s.store.CreateLink(ctx, db.CreateLinkParams{Code: code, URL: rawURL})
		if errors.Is(err, pgx.ErrNoRows) {
			return db.Link{}, ErrCodeTaken
		}
		return l, err
	}
	for range maxAttempts {
		c, err := shortcode.Random(shortcode.DefaultLength)
		if err != nil {
			return db.Link{}, err
		}
		l, err := s.store.CreateLink(ctx, db.CreateLinkParams{Code: c, URL: rawURL})
		if errors.Is(err, pgx.ErrNoRows) {
			continue // collision, try another code
		}
		return l, err
	}
	return db.Link{}, fmt.Errorf("no free code after %d attempts", maxAttempts)
}

// Resolve returns the long URL for a code and counts the click.
// It reads Redis first and falls back to Postgres on a miss or a Redis error.
func (s *Service) Resolve(ctx context.Context, code string) (string, error) {
	u, ok, err := s.cache.Get(ctx, code)
	if err != nil {
		s.log.WarnContext(ctx, "cache get failed, using postgres", "code", code, "err", err)
	}
	if !ok {
		l, err := s.store.GetLinkByCode(ctx, code)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		if err != nil {
			return "", err
		}
		u = l.URL
		if err := s.cache.Set(ctx, code, u, s.cacheTTL); err != nil {
			s.log.WarnContext(ctx, "cache set failed", "code", code, "err", err)
		}
	}
	if s.clicks != nil {
		s.clicks.Inc(code)
	}
	return u, nil
}

// Get returns the stored link with its click count.
func (s *Service) Get(ctx context.Context, code string) (db.Link, error) {
	l, err := s.store.GetLinkByCode(ctx, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Link{}, ErrNotFound
	}
	return l, err
}

// Delete removes the link from Postgres and then from the cache.
func (s *Service) Delete(ctx context.Context, code string) error {
	n, err := s.store.DeleteLink(ctx, code)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	if err := s.cache.Delete(ctx, code); err != nil {
		// The entry expires after cacheTTL anyway, so log and move on.
		s.log.WarnContext(ctx, "cache delete failed", "code", code, "err", err)
	}
	return nil
}

func checkURL(raw string) error {
	if len(raw) == 0 || len(raw) > 2048 {
		return ErrInvalidURL
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ErrInvalidURL
	}
	return nil
}
