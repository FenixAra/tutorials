package store

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// Runs only against dynamodb-local:
//
//	DDB_ENDPOINT=http://127.0.0.1:18001 go test ./internal/store/
func TestStoreDynamoDBLocal(t *testing.T) {
	ep := os.Getenv("DDB_ENDPOINT")
	if ep == "" {
		t.Skip("DDB_ENDPOINT not set")
	}
	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("ap-south-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("local", "local", "")))
	if err != nil {
		t.Fatal(err)
	}
	db := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) { o.BaseEndpoint = aws.String(ep) })
	table := "shorty-test-" + time.Now().Format("150405")
	_, err = db.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName:   aws.String(table),
		BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("PK"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("SK"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("PK"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("SK"), KeyType: types.KeyTypeRange},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := New(db, table)

	if _, err := s.Create(ctx, "golang", "https://go.dev/", time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, "golang", "https://example.com/", time.Now()); !errors.Is(err, ErrCodeTaken) {
		t.Fatalf("second create: %v", err)
	}
	for range 3 {
		u, err := s.Resolve(ctx, "golang")
		if err != nil || u != "https://go.dev/" {
			t.Fatalf("resolve: %q %v", u, err)
		}
	}
	l, err := s.Get(ctx, "golang")
	if err != nil || l.Clicks != 3 {
		t.Fatalf("get: %+v %v", l, err)
	}
	if _, err := s.Resolve(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("resolve unknown: %v", err)
	}
	if _, err := s.Get(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get unknown: %v (Resolve must not create an item)", err)
	}
	if err := s.Delete(ctx, "golang"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, "golang"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete: %v", err)
	}
}
