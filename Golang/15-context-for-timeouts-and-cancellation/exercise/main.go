// Exercise solution: ask two mirrors, keep the first answer, cancel the other.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var errLostRace = errors.New("another mirror answered first")

func fetch(ctx context.Context, name string, d time.Duration) (string, error) {
	select {
	case <-time.After(d):
		return "price from " + name, nil
	case <-ctx.Done():
		return "", context.Cause(ctx)
	}
}

func main() {
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)

	type answer struct {
		name, val string
		err       error
	}
	answers := make(chan answer, 2)
	mirrors := map[string]time.Duration{"mirror-a": 300 * time.Millisecond, "mirror-b": 120 * time.Millisecond}
	for name, d := range mirrors {
		go func() {
			v, err := fetch(ctx, name, d)
			answers <- answer{name, v, err}
		}()
	}

	first := <-answers
	cancel(errLostRace)
	fmt.Println("winner:", first.val)

	loser := <-answers
	fmt.Printf("%s stopped: %v\n", loser.name, loser.err)
}
