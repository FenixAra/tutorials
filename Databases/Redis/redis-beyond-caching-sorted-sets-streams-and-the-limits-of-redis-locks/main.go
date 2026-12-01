package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	demo := flag.String("demo", "leaderboard", "leaderboard | stream | lock | lock-fenced")
	flag.Parse()
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{Addr: os.Getenv("REDIS_ADDR")})
	defer rdb.Close()

	var err error
	switch *demo {
	case "leaderboard":
		err = leaderboard(ctx, rdb)
	case "stream":
		err = streams(ctx, rdb)
	case "lock", "lock-fenced":
		db, perr := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
		if perr != nil {
			log.Fatal(perr)
		}
		defer db.Close()
		err = locks(ctx, rdb, db, *demo == "lock-fenced")
	default:
		log.Fatalf("unknown demo %q", *demo)
	}
	if err != nil {
		log.Fatal(err)
	}
}
