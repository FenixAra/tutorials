package main

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

const board = "shorty:top:2026-12"

// leaderboard counts clicks per short code in a sorted set. ZINCRBY is
// atomic, so many API instances can bump the same member at once.
func leaderboard(ctx context.Context, rdb *redis.Client) error {
	rdb.Del(ctx, board)

	clicks := []string{"go-docs", "abc123", "go-docs", "pg18", "abc123", "go-docs", "pg18", "zz9"}
	for _, code := range clicks {
		if err := rdb.ZIncrBy(ctx, board, 1, code).Err(); err != nil {
			return err
		}
	}

	top, err := rdb.ZRangeArgsWithScores(ctx, redis.ZRangeArgs{
		Key: board, Start: 0, Stop: 2, Rev: true,
	}).Result()
	if err != nil {
		return err
	}
	fmt.Println("top 3:")
	for i, z := range top {
		fmt.Printf("  %d. %-8s %v\n", i+1, z.Member, z.Score)
	}

	rank, _ := rdb.ZRevRank(ctx, board, "zz9").Result()
	total, _ := rdb.ZCard(ctx, board).Result()
	fmt.Printf("zz9 is rank %d of %d\n", rank+1, total)

	// Everything with at least 2 clicks, no full scan needed.
	two, _ := rdb.ZRangeArgs(ctx, redis.ZRangeArgs{
		Key: board, ByScore: true, Start: "2", Stop: "+inf",
	}).Result()
	fmt.Println("2 or more clicks:", two)
	return nil
}
