// Package taskcreds shows where the AWS SDK finds task role credentials in ECS.
// ECS sets AWS_CONTAINER_CREDENTIALS_RELATIVE_URI in every container of a task
// that has a task role; the SDK calls http://169.254.170.2$URI to get
// short-lived keys. Here a local server plays the part of that endpoint.
package taskcreds

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
)

func TestSDKUsesContainerCredentials(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		json.NewEncoder(w).Encode(map[string]string{
			"AccessKeyId":     "ASIAEXAMPLEEXAMPLE00",
			"SecretAccessKey": "not-a-real-secret",
			"Token":           "not-a-real-session-token",
			"Expiration":      time.Now().Add(6 * time.Hour).UTC().Format(time.RFC3339),
			"RoleArn":         "arn:aws:iam::111122223333:role/shorty-task",
		})
	}))
	defer srv.Close()

	// Keep the test away from any real credentials on this machine.
	dir := t.TempDir()
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "none"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "none"))
	t.Setenv("AWS_ACCESS_KEY_ID", "")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "")
	t.Setenv("AWS_PROFILE", "")
	t.Setenv("AWS_REGION", "ap-south-1")
	// In ECS this is AWS_CONTAINER_CREDENTIALS_RELATIVE_URI=/v2/credentials/<id>
	// against 169.254.170.2. The FULL_URI form lets us point at loopback.
	t.Setenv("AWS_CONTAINER_CREDENTIALS_FULL_URI", srv.URL+"/v2/credentials/abc")

	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	creds, err := cfg.Credentials.Retrieve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("source=%s key=%s expires=%s", creds.Source, creds.AccessKeyID, creds.Expires.Format(time.RFC3339))
	if creds.AccessKeyID != "ASIAEXAMPLEEXAMPLE00" || !creds.CanExpire {
		t.Fatalf("unexpected creds: %+v", creds)
	}
	// The SDK caches them until close to expiry, so a second call is free.
	if _, err := cfg.Credentials.Retrieve(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("credential endpoint called %d times, want 1", n)
	}
}
