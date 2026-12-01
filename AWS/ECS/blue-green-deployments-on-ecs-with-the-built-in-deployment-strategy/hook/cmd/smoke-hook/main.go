// Command smoke-hook is the Lambda function behind the POST_TEST_TRAFFIC_SHIFT
// lifecycle hook. Build: GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap ./cmd/smoke-hook
package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/fenixara/shorty-bluegreen-hook/smoke"
)

func main() {
	h := &smoke.Hook{
		BaseURL:    os.Getenv("TEST_BASE_URL"),
		TestHeader: map[string]string{os.Getenv("TEST_HEADER_NAME"): os.Getenv("TEST_HEADER_VALUE")},
		HTTP: &http.Client{
			Timeout: 5 * time.Second,
			// shorty answers redirects with 302; we want to see the 302, not go.dev
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		Log:      slog.New(slog.NewJSONHandler(os.Stdout, nil)),
		MaxTries: 5,
	}
	lambda.Start(h.Handle)
}
