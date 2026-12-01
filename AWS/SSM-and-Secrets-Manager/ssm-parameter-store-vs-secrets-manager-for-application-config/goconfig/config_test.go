package awsconfig

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

// fakeAWS answers the two JSON-protocol calls we use, so the test never
// leaves the machine.
func fakeAWS(t *testing.T, smCalls *int32) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var in map[string]any
		json.Unmarshal(body, &in)
		w.Header().Set("Content-Type", "application/x-amz-json-1.1")
		switch r.Header.Get("X-Amz-Target") {
		case "AmazonSSM.GetParametersByPath":
			if in["NextToken"] == nil {
				json.NewEncoder(w).Encode(map[string]any{
					"Parameters": []map[string]any{
						{"Name": "/shorty/prod/CACHE_TTL", "Type": "String", "Value": "24h"},
						{"Name": "/shorty/prod/BASE_URL", "Type": "String", "Value": "https://sho.example.com"},
					},
					"NextToken": "page2",
				})
				return
			}
			json.NewEncoder(w).Encode(map[string]any{
				"Parameters": []map[string]any{
					{"Name": "/shorty/prod/REDIS_URL", "Type": "SecureString", "Value": "rediss://:pw@redis.example.com:6379"},
				},
			})
		case "secretsmanager.GetSecretValue":
			atomic.AddInt32(smCalls, 1)
			json.NewEncoder(w).Encode(map[string]any{
				"ARN":          "arn:aws:secretsmanager:ap-south-1:111122223333:secret:shorty/prod/db-AbCdEf",
				"Name":         in["SecretId"],
				"SecretString": `{"username":"shorty_app","password":"not-a-real-password"}`,
			})
		default:
			t.Errorf("unexpected call %q", r.Header.Get("X-Amz-Target"))
			w.WriteHeader(400)
		}
	}))
}

func testConfig(url string) aws.Config {
	return aws.Config{
		Region:       "ap-south-1",
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint: aws.String(url),
	}
}

func TestLoadParamsPaginates(t *testing.T) {
	var n int32
	srv := fakeAWS(t, &n)
	defer srv.Close()
	got, err := LoadParams(context.Background(), ssm.NewFromConfig(testConfig(srv.URL)), "/shorty/prod/")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got["CACHE_TTL"] != "24h" || got["REDIS_URL"] == "" {
		t.Fatalf("got %v", got)
	}
}

func TestSecretCache(t *testing.T) {
	var n int32
	srv := fakeAWS(t, &n)
	defer srv.Close()
	c := NewSecretCache(secretsmanager.NewFromConfig(testConfig(srv.URL)), time.Minute)
	ctx := context.Background()
	for range 5 {
		d, err := c.DB(ctx, "shorty/prod/db")
		if err != nil {
			t.Fatal(err)
		}
		if d.Username != "shorty_app" {
			t.Fatalf("got %+v", d)
		}
	}
	if n != 1 {
		t.Fatalf("want 1 call to Secrets Manager, got %d", n)
	}
	c.Forget("shorty/prod/db")
	c.Get(ctx, "shorty/prod/db")
	if n != 2 {
		t.Fatalf("want a fresh call after Forget, got %d", n)
	}
}
