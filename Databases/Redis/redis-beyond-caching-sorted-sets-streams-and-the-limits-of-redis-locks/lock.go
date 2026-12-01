package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var ErrNotAcquired = errors.New("lock not acquired")

// acquire takes the lock with SET NX PX and, in the same script, hands out
// the next fencing token from a counter that never goes back.
var acquire = redis.NewScript(`
if redis.call("SET", KEYS[1], ARGV[1], "NX", "PX", ARGV[2]) then
  return redis.call("INCR", KEYS[2])
end
return 0
`)

// release deletes the lock only if we still own it.
var release = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
end
return 0
`)

type Lock struct {
	rdb   *redis.Client
	key   string
	owner string
	Token int64
}

func Acquire(ctx context.Context, rdb *redis.Client, key string, ttl time.Duration) (*Lock, error) {
	owner := rand.Text()
	tok, err := acquire.Run(ctx, rdb, []string{key, key + ":fence"}, owner, ttl.Milliseconds()).Int64()
	if err != nil {
		return nil, err
	}
	if tok == 0 {
		return nil, ErrNotAcquired
	}
	return &Lock{rdb: rdb, key: key, owner: owner, Token: tok}, nil
}

func (l *Lock) Release(ctx context.Context) (bool, error) {
	n, err := release.Run(ctx, l.rdb, []string{l.key}, l.owner).Int64()
	return n == 1, err
}

// write is the storage side. With fenced=true it refuses any token that is
// not newer than the last one it accepted.
func write(ctx context.Context, db *pgxpool.Pool, who string, token int64, fenced bool) error {
	sql := `UPDATE invoice_counter SET last_writer = $1, fence = $2, n = n + 1 WHERE id = 1`
	if fenced {
		sql += ` AND fence < $2`
	}
	tag, err := db.Exec(ctx, sql, who, token)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%s: stale token %d rejected", who, token)
	}
	return nil
}

// locks plays the classic failure: A takes the lock, pauses longer than the
// TTL (GC, a slow disk, a laptop going to sleep), B takes the lock, and then
// A wakes up still believing it holds the lock.
func locks(ctx context.Context, rdb *redis.Client, db *pgxpool.Pool, fenced bool) error {
	rdb.Del(ctx, "lock:invoice", "lock:invoice:fence")
	if _, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS invoice_counter (
			id int PRIMARY KEY, n int NOT NULL, fence bigint NOT NULL, last_writer text);
		TRUNCATE invoice_counter;
		INSERT INTO invoice_counter VALUES (1, 0, 0, NULL);`); err != nil {
		return err
	}

	var wg sync.WaitGroup
	aHasLock := make(chan struct{})

	wg.Go(func() {
		l, err := Acquire(ctx, rdb, "lock:invoice", 500*time.Millisecond)
		if err != nil {
			fmt.Println("A:", err)
			return
		}
		fmt.Printf("A got the lock, token %d\n", l.Token)
		close(aHasLock)
		time.Sleep(800 * time.Millisecond) // the pause
		fmt.Println("A wakes up and writes:", errString(write(ctx, db, "A", l.Token, fenced)))
		ok, _ := l.Release(ctx)
		fmt.Println("A release deleted the key:", ok)
	})

	wg.Go(func() {
		<-aHasLock
		if _, err := Acquire(ctx, rdb, "lock:invoice", 5*time.Second); err != nil {
			fmt.Println("B first try:", err)
		}
		time.Sleep(600 * time.Millisecond) // A's lock has expired by now
		l, err := Acquire(ctx, rdb, "lock:invoice", 5*time.Second)
		if err != nil {
			fmt.Println("B:", err)
			return
		}
		fmt.Printf("B got the lock, token %d\n", l.Token)
		fmt.Println("B writes:", errString(write(ctx, db, "B", l.Token, fenced)))
		time.Sleep(400 * time.Millisecond)
		l.Release(ctx)
	})
	wg.Wait()

	var n int
	var last string
	db.QueryRow(ctx, `SELECT n, last_writer FROM invoice_counter WHERE id = 1`).Scan(&n, &last)
	fmt.Printf("writes=%d last writer=%s\n", n, last)
	return nil
}

func errString(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}
