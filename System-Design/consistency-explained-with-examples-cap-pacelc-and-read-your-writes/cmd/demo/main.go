package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"time"

	"example.com/consistency/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	primary, err := pgxpool.New(ctx, os.Getenv("PRIMARY_URL"))
	if err != nil {
		log.Fatal(err)
	}
	replica, err := pgxpool.New(ctx, os.Getenv("REPLICA_URL"))
	if err != nil {
		log.Fatal(err)
	}
	d := &db.DB{Primary: primary, Replica: replica}

	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := primary.Exec(ctx, string(schema)); err != nil {
		log.Fatal(err)
	}

	mode := "all"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	switch mode {
	case "stale":
		stale(ctx, d)
	case "ryw":
		readYourWrites(ctx, d)
	case "lag":
		measureLag(ctx, d)
	case "writes":
		measureWrites(ctx, d)
	default:
		stale(ctx, d)
		readYourWrites(ctx, d)
	}
}

func signup(ctx context.Context, d *db.DB, email string) (string, error) {
	return d.Write(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "INSERT INTO users (email, name) VALUES ($1, $2)", email, "Asha")
		return err
	})
}

func findUser(ctx context.Context, p *pgxpool.Pool, email string) (string, error) {
	var name string
	err := p.QueryRow(ctx, "SELECT name FROM users WHERE email = $1", email).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return name, err
}

// Scenario 1: sign up, then read the profile from the replica straight away.
func stale(ctx context.Context, d *db.DB) {
	email := fmt.Sprintf("asha+%d@example.com", time.Now().UnixNano())
	if _, err := signup(ctx, d, email); err != nil {
		log.Fatal(err)
	}
	start := time.Now()
	name, err := findUser(ctx, d.Replica, email)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("stale: replica right after signup: found=%v\n", name != "")
	for name == "" {
		time.Sleep(50 * time.Millisecond)
		if name, err = findUser(ctx, d.Replica, email); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("stale: replica caught up after %s\n", time.Since(start).Round(10*time.Millisecond))
}

// Scenario 2: the same, but the read goes through the LSN check.
func readYourWrites(ctx context.Context, d *db.DB) {
	email := fmt.Sprintf("asha+%d@example.com", time.Now().UnixNano())
	lsn, err := signup(ctx, d, email)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ryw: signup committed at LSN %s\n", lsn)
	start := time.Now()
	for _, wait := range []time.Duration{0, 1 * time.Second, 1500 * time.Millisecond} {
		time.Sleep(wait)
		pool, which, err := d.Reader(ctx, lsn)
		if err != nil {
			log.Fatal(err)
		}
		name, err := findUser(ctx, pool, email)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("ryw: t+%.1fs read from %-8s found=%v\n", time.Since(start).Seconds(), which, name != "")
	}
}

// Scenario 3: how long does "eventually" take with no artificial delay?
func measureLag(ctx context.Context, d *db.DB) {
	var samples []time.Duration
	for i := range 200 {
		email := fmt.Sprintf("lag+%d-%d@example.com", time.Now().UnixNano(), i)
		if _, err := signup(ctx, d, email); err != nil {
			log.Fatal(err)
		}
		start := time.Now()
		for {
			name, err := findUser(ctx, d.Replica, email)
			if err != nil {
				log.Fatal(err)
			}
			if name != "" {
				break
			}
		}
		samples = append(samples, time.Since(start))
	}
	slices.Sort(samples)
	pct := func(p float64) time.Duration { return samples[int(p*float64(len(samples)-1))] }
	fmt.Printf("lag: %d writes, p50=%s p99=%s max=%s\n", len(samples),
		pct(0.50).Round(time.Microsecond), pct(0.99).Round(time.Microsecond), samples[len(samples)-1].Round(time.Microsecond))
}

// Scenario 4: what does each signup cost on the primary? Run it once with
// the default async replication and once with synchronous_commit=remote_apply.
func measureWrites(ctx context.Context, d *db.DB) {
	var mode string
	if err := d.Primary.QueryRow(ctx, "SHOW synchronous_commit").Scan(&mode); err != nil {
		log.Fatal(err)
	}
	var samples []time.Duration
	for i := range 200 {
		email := fmt.Sprintf("w+%d-%d@example.com", time.Now().UnixNano(), i)
		start := time.Now()
		if _, err := signup(ctx, d, email); err != nil {
			log.Fatal(err)
		}
		samples = append(samples, time.Since(start))
	}
	slices.Sort(samples)
	pct := func(p float64) time.Duration { return samples[int(p*float64(len(samples)-1))] }
	fmt.Printf("writes (synchronous_commit=%s): p50=%s p99=%s\n", mode,
		pct(0.50).Round(time.Microsecond), pct(0.99).Round(time.Microsecond))
}
