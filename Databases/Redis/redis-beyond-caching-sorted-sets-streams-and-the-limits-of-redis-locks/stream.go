package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	stream = "shorty:previews"
	group  = "workers"
)

// streams shows a job queue on a Redis stream with one consumer group.
// c1 reads two jobs, finishes one and "crashes". c2 does the rest and
// later claims the job c1 left behind.
func streams(ctx context.Context, rdb *redis.Client) error {
	rdb.Del(ctx, stream)

	for i := 1; i <= 5; i++ {
		id, err := rdb.XAdd(ctx, &redis.XAddArgs{
			Stream: stream,
			MaxLen: 10000, Approx: true, // keep the stream from growing forever
			Values: map[string]any{"code": fmt.Sprintf("code-%d", i)},
		}).Result()
		if err != nil {
			return err
		}
		if i == 1 {
			fmt.Println("first id:", id)
		}
	}

	// "0" = the group starts at the beginning of the stream.
	if err := rdb.XGroupCreateMkStream(ctx, stream, group, "0").Err(); err != nil {
		return err
	}

	read := func(consumer string, n int64) []redis.XMessage {
		res, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group: group, Consumer: consumer,
			Streams: []string{stream, ">"}, // ">" = never delivered to anyone
			Count:   n, Block: 100 * time.Millisecond,
		}).Result()
		if err != nil || len(res) == 0 {
			return nil
		}
		return res[0].Messages
	}

	c1 := read("c1", 2)
	fmt.Printf("c1 got %s and %s\n", c1[0].Values["code"], c1[1].Values["code"])
	rdb.XAck(ctx, stream, group, c1[0].ID)
	fmt.Println("c1 acked the first one and crashed")

	for _, m := range read("c2", 10) {
		// XACKDEL (Redis 8.2+) acks and deletes the entry in one call.
		rdb.XAckDel(ctx, stream, group, "ACKED", m.ID)
		fmt.Println("c2 done", m.Values["code"])
	}

	p, _ := rdb.XPending(ctx, stream, group).Result()
	fmt.Printf("pending=%d consumers=%v\n", p.Count, p.Consumers)

	time.Sleep(600 * time.Millisecond)
	claimed, _, err := rdb.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream: stream, Group: group, Consumer: "c2",
		MinIdle: 500 * time.Millisecond, Start: "0", Count: 10,
	}).Result()
	if err != nil {
		return err
	}
	for _, m := range claimed {
		fmt.Println("c2 claimed", m.Values["code"], "from c1")
		rdb.XAckDel(ctx, stream, group, "ACKED", m.ID)
	}

	p, _ = rdb.XPending(ctx, stream, group).Result()
	n, _ := rdb.XLen(ctx, stream).Result()
	fmt.Printf("pending=%d stream length=%d\n", p.Count, n)
	return nil
}
