package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrUserLeft = errors.New("user closed the page")

// slowLookup stands in for any call that can take a while.
func slowLookup(ctx context.Context, d time.Duration) (string, error) {
	select {
	case <-time.After(d):
		return "result", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	// 1. WithTimeout
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := slowLookup(ctx, time.Second)
	fmt.Println("timeout:", err, "| is DeadlineExceeded:", errors.Is(err, context.DeadlineExceeded))

	// 2. WithCancelCause: say WHY it was cancelled.
	ctx2, cancel2 := context.WithCancelCause(context.Background())
	go func() {
		time.Sleep(100 * time.Millisecond)
		cancel2(ErrUserLeft)
	}()
	_, err = slowLookup(ctx2, time.Second)
	fmt.Println("cancel cause: err =", err, "| cause =", context.Cause(ctx2))

	// 3. WithTimeoutCause: a timeout with a better message.
	ctx3, cancel3 := context.WithTimeoutCause(context.Background(), 100*time.Millisecond,
		errors.New("price API took longer than 100ms"))
	defer cancel3()
	_, err = slowLookup(ctx3, time.Second)
	fmt.Println("timeout cause: err =", err, "| cause =", context.Cause(ctx3))

	// 4. A child can only be shorter than its parent.
	parent, cancelP := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancelP()
	child, cancelC := context.WithTimeout(parent, 5*time.Second)
	defer cancelC()
	dl, _ := child.Deadline()
	fmt.Println("child deadline in about:", time.Until(dl).Round(50*time.Millisecond))

	// 5. AfterFunc runs cleanup when the context ends.
	ctx5, cancel5 := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	context.AfterFunc(ctx5, func() {
		fmt.Println("afterfunc: closing the connection")
		close(stopped)
	})
	cancel5()
	<-stopped
}
