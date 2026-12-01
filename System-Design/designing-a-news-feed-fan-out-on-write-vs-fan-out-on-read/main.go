package main

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

//go:embed schema.sql
var schema string

const users = 20000

func main() {
	ctx := context.Background()
	db, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	check(err)
	defer db.Close()
	rdb := redis.NewClient(&redis.Options{Addr: os.Getenv("REDIS_ADDR")})
	defer rdb.Close()

	check(seed(ctx, db, rdb))
	f := &Feed{DB: db, RDB: rdb, Celeb: 10000}

	// 1. A normal author and the celebrity post once each.
	_, n, err := f.Publish(ctx, 42, "hello from a normal account")
	check(err)
	fmt.Printf("normal author: %d inbox writes\n", n)
	_, n, err = f.Publish(ctx, 1, "hello from the celebrity")
	check(err)
	fmt.Printf("celebrity: %d inbox writes (pulled at read time)\n", n)

	// 2. What it would cost to fan out the celebrity post anyway.
	start := time.Now()
	n, err = f.fanOut(ctx, 1, 0)
	check(err)
	fmt.Printf("forced celebrity fan-out: %d inbox writes in %v\n", n, time.Since(start).Round(time.Millisecond))
	pipe := rdb.Pipeline() // undo the fake post id 0
	for i := int64(1); i <= users; i++ {
		pipe.ZRem(ctx, inboxKey(i), 0)
	}
	_, err = pipe.Exec(ctx)
	check(err)

	// 3. Lots of normal posts, a few more celebrity posts.
	start = time.Now()
	writes := 0
	for i := range 2000 {
		author := int64(2 + rand.IntN(users-1))
		if i%400 == 0 {
			author = 1
		}
		_, n, err := f.Publish(ctx, author, fmt.Sprintf("post %d", i))
		check(err)
		writes += n
	}
	fmt.Printf("2000 posts: %d inbox writes in %v\n", writes, time.Since(start).Round(time.Millisecond))

	// 4. Late follow with backfill.
	check(f.Follow(ctx, 7, 99))

	// 5. The hybrid feed must match the pure pull feed for everyone we check.
	var pullTime, hybridTime time.Duration
	mismatch := 0
	sample := 300
	for range sample {
		u := int64(2 + rand.IntN(users-1))
		t := time.Now()
		a, err := f.ReadPull(ctx, u, 20)
		check(err)
		pullTime += time.Since(t)
		t = time.Now()
		b, err := f.ReadHybrid(ctx, u, 20)
		check(err)
		hybridTime += time.Since(t)
		if !slices.Equal(a, b) {
			mismatch++
		}
	}
	fmt.Printf("checked %d feeds, mismatches=%d\n", sample, mismatch)
	fmt.Printf("avg read: pull %v, hybrid %v\n",
		(pullTime / time.Duration(sample)).Round(time.Microsecond),
		(hybridTime / time.Duration(sample)).Round(time.Microsecond))

	mem, _ := rdb.MemoryUsage(ctx, inboxKey(7)).Result()
	size, _ := rdb.ZCard(ctx, inboxKey(7)).Result()
	fmt.Printf("user 7 inbox: %d ids, %d bytes\n", size, mem)
}

// seed: user 1 is followed by everyone, everyone else follows 50 random people.
func seed(ctx context.Context, db *pgxpool.Pool, rdb *redis.Client) error {
	rdb.FlushDB(ctx)
	_, err := db.Exec(ctx, `
		DROP TABLE IF EXISTS posts, follows, users;
	`+schema+`
		SELECT setseed(0.42);
		INSERT INTO users (id, name) SELECT g, 'user' || g FROM generate_series(1, 20000) g;
		INSERT INTO follows SELECT g, 1 FROM generate_series(2, 20000) g;
		INSERT INTO follows
		SELECT DISTINCT g, 2 + floor(random() * 19999)::bigint
		FROM generate_series(2, 20000) g, generate_series(1, 50)
		ON CONFLICT DO NOTHING;
		DELETE FROM follows WHERE follower_id = followee_id;
		UPDATE users u SET follower_count = c.n
		FROM (SELECT followee_id, count(*) n FROM follows GROUP BY 1) c
		WHERE u.id = c.followee_id;
		ANALYZE;`)
	return err
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
