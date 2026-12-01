package main

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	FeedCap = 800 // posts kept per inbox
)

type Feed struct {
	DB    *pgxpool.Pool
	RDB   *redis.Client
	Celeb int // authors with this many followers or more are not fanned out
}

func inboxKey(user int64) string { return "feed:" + strconv.FormatInt(user, 10) }

// Publish stores the post and, for normal authors, pushes its id into every
// follower's inbox. Returns how many inboxes were written.
func (f *Feed) Publish(ctx context.Context, author int64, body string) (int64, int, error) {
	var id int64
	var followers int
	err := f.DB.QueryRow(ctx, `
		INSERT INTO posts (author_id, body) VALUES ($1, $2)
		RETURNING id, (SELECT follower_count FROM users WHERE id = $1)`,
		author, body).Scan(&id, &followers)
	if err != nil {
		return 0, 0, err
	}
	if followers >= f.Celeb {
		return id, 0, nil // celebrity: readers pull this at read time
	}
	n, err := f.fanOut(ctx, author, id)
	return id, n, err
}

func (f *Feed) fanOut(ctx context.Context, author, postID int64) (int, error) {
	rows, err := f.DB.Query(ctx, `SELECT follower_id FROM follows WHERE followee_id = $1`, author)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	pipe := f.RDB.Pipeline()
	n := 0
	for rows.Next() {
		var follower int64
		if err := rows.Scan(&follower); err != nil {
			return 0, err
		}
		key := inboxKey(follower)
		pipe.ZAdd(ctx, key, redis.Z{Score: float64(postID), Member: postID})
		pipe.ZRemRangeByRank(ctx, key, 0, -FeedCap-1) // keep the newest FeedCap
		n++
		if n%500 == 0 { // don't build one giant pipeline
			if _, err := pipe.Exec(ctx); err != nil {
				return n, err
			}
		}
	}
	if err := rows.Err(); err != nil {
		return n, err
	}
	_, err = pipe.Exec(ctx)
	return n, err
}

// ReadPull is pure fan-out on read: ask the database every time.
func (f *Feed) ReadPull(ctx context.Context, user int64, limit int) ([]int64, error) {
	return f.ids(ctx, `
		SELECT p.id FROM follows fo
		JOIN posts p ON p.author_id = fo.followee_id
		WHERE fo.follower_id = $1
		ORDER BY p.id DESC LIMIT $2`, user, limit)
}

// ReadHybrid reads the precomputed inbox and merges in recent posts from
// the celebrities this user follows.
func (f *Feed) ReadHybrid(ctx context.Context, user int64, limit int) ([]int64, error) {
	members, err := f.RDB.ZRevRange(ctx, inboxKey(user), 0, int64(limit-1)).Result()
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(members)+limit)
	for _, m := range members {
		id, _ := strconv.ParseInt(m, 10, 64)
		ids = append(ids, id)
	}

	celeb, err := f.ids(ctx, `
		SELECT p.id FROM follows fo
		JOIN users u ON u.id = fo.followee_id AND u.follower_count >= $3
		JOIN LATERAL (
			SELECT id FROM posts WHERE author_id = u.id ORDER BY id DESC LIMIT $2
		) p ON true
		WHERE fo.follower_id = $1`, user, limit, f.Celeb)
	if err != nil {
		return nil, err
	}

	ids = append(ids, celeb...)
	slices.SortFunc(ids, func(a, b int64) int { return cmp.Compare(b, a) }) // newest first
	ids = slices.Compact(ids)
	if len(ids) > limit {
		ids = ids[:limit]
	}
	return ids, nil
}

// Follow adds the edge and backfills the new followee's recent posts into
// the inbox, otherwise the feed only shows them from the next post on.
func (f *Feed) Follow(ctx context.Context, follower, followee int64) error {
	tag, err := f.DB.Exec(ctx, `INSERT INTO follows VALUES ($1, $2) ON CONFLICT DO NOTHING`, follower, followee)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	var followers int
	if err := f.DB.QueryRow(ctx, `UPDATE users SET follower_count = follower_count + 1
		WHERE id = $1 RETURNING follower_count`, followee).Scan(&followers); err != nil {
		return err
	}
	if followers >= f.Celeb {
		return nil
	}
	recent, err := f.ids(ctx, `SELECT id FROM posts WHERE author_id = $1 ORDER BY id DESC LIMIT 50`, followee)
	if err != nil || len(recent) == 0 {
		return err
	}
	zs := make([]redis.Z, len(recent))
	for i, id := range recent {
		zs[i] = redis.Z{Score: float64(id), Member: id}
	}
	return f.RDB.ZAdd(ctx, inboxKey(follower), zs...).Err()
}

func (f *Feed) ids(ctx context.Context, sql string, args ...any) ([]int64, error) {
	rows, err := f.DB.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("query: %w", err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
