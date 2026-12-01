package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func newClient(ctx context.Context) (*dynamodb.Client, error) {
	endpoint := os.Getenv("DDB_ENDPOINT") // e.g. http://localhost:8000 for dynamodb-local
	opts := []func(*config.LoadOptions) error{config.WithRegion("ap-south-1")}
	if endpoint != "" {
		// dynamodb-local accepts any keys; never put real ones here.
		opts = append(opts, config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider("local", "local", "")))
	}
	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, err
	}
	return dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	}), nil
}

func main() {
	ctx := context.Background()
	client, err := newClient(ctx)
	if err != nil {
		log.Fatal(err)
	}
	s := &Store{db: client, table: "shorty"}
	if err := s.CreateTable(ctx); err != nil {
		log.Fatal("create table: ", err)
	}

	day1 := time.Date(2026, 11, 17, 10, 0, 0, 0, time.UTC)
	must(s.CreateLink(ctx, "go-1-27", "https://go.dev/doc/go1.27", "u42", day1))
	must(s.CreateLink(ctx, "pg-18", "https://www.postgresql.org/docs/18/", "u42", day1.Add(time.Hour)))
	must(s.CreateLink(ctx, "tf-docs", "https://developer.hashicorp.com/terraform", "u7", day1))
	fmt.Println("taken:", s.CreateLink(ctx, "pg-18", "https://example.com", "u7", day1))

	url, err := s.Resolve(ctx, "go-1-27")
	fmt.Println("resolve go-1-27:", url, err)
	_, err = s.Resolve(ctx, "nope")
	fmt.Println("resolve nope:", err)

	for i, n := range []int64{12, 30, 7} {
		must(s.AddClicks(ctx, "go-1-27", n, day1.AddDate(0, 0, i)))
	}
	must(s.AddClicks(ctx, "go-1-27", 5, day1.AddDate(0, 0, 2)))
	fmt.Println("clicks on a missing link:", s.AddClicks(ctx, "nope", 1, day1) != nil)

	days, err := s.DailyClicks(ctx, "go-1-27", day1, day1.AddDate(0, 0, 2))
	must(err)
	for _, d := range days {
		fmt.Printf("  %s  %d\n", d.SK, d.Clicks)
	}

	links, err := s.LinksByOwner(ctx, "u42", 10)
	must(err)
	for _, l := range links {
		fmt.Printf("  u42: %-8s clicks=%-3d %s\n", l.Code, l.Clicks, l.URL)
	}

	n, err := s.DeleteLink(ctx, "go-1-27")
	fmt.Println("deleted items:", n, err)
	_, err = s.Resolve(ctx, "go-1-27")
	fmt.Println("resolve after delete:", err)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
