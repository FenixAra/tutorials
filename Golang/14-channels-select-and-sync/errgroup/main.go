package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

func check(ctx context.Context, id int) error {
	select {
	case <-time.After(time.Duration(100+id*20) * time.Millisecond):
	case <-ctx.Done():
		fmt.Printf("check %d stopped: %v\n", id, ctx.Err())
		return ctx.Err()
	}
	if id == 3 {
		return errors.New("check 3: host unreachable")
	}
	fmt.Printf("check %d ok\n", id)
	return nil
}

func main() {
	g, ctx := errgroup.WithContext(context.Background())
	g.SetLimit(3) // at most 3 checks at the same time

	for id := range 8 {
		g.Go(func() error {
			return check(ctx, id)
		})
	}

	if err := g.Wait(); err != nil {
		fmt.Println("first error:", err)
	}
}
