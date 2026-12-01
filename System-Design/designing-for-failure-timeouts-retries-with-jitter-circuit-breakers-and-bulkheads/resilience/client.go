package resilience

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// Checker asks a URL-scanning service whether a long URL is safe before
// shorty stores it. It is the one outbound call in shorty's create path.
type Checker struct {
	Endpoint   string        // e.g. http://scanner.internal/check
	HTTP       *http.Client  // with its own Timeout as a last line of defence
	PerAttempt time.Duration // timeout for one try
	Retry      Retry
	Breaker    *Breaker
	Bulkhead   *Bulkhead
}

// Check: bulkhead -> retry -> breaker -> one attempt with a timeout.
func (c *Checker) Check(ctx context.Context, longURL string) error {
	return c.Bulkhead.Do(ctx, func(ctx context.Context) error {
		return c.Retry.Do(ctx, func(ctx context.Context) error {
			return c.Breaker.Do(ctx, func(ctx context.Context) error {
				return c.attempt(ctx, longURL)
			})
		})
	})
}

func (c *Checker) attempt(ctx context.Context, longURL string) error {
	ctx, cancel := context.WithTimeout(ctx, c.PerAttempt)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Endpoint+"?url="+url.QueryEscape(longURL), nil)
	if err != nil {
		return Permanent{err}
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err // timeouts and connection errors are worth a retry
	}
	resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusOK:
		return nil
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		return fmt.Errorf("scanner: %s", resp.Status)
	default:
		return Permanent{fmt.Errorf("scanner: %s", resp.Status)} // 4xx: our request is wrong, retrying won't fix it
	}
}
