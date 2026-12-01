// Package main is shorty's links and clicks modelled in one DynamoDB table.
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

var (
	ErrCodeTaken = errors.New("code already taken")
	ErrNotFound  = errors.New("link not found")
)

// Link is the META item of a link's item collection.
type Link struct {
	PK        string    `dynamodbav:"PK"`
	SK        string    `dynamodbav:"SK"`
	GSI1PK    string    `dynamodbav:"GSI1PK"`
	GSI1SK    string    `dynamodbav:"GSI1SK"`
	Type      string    `dynamodbav:"type"`
	Code      string    `dynamodbav:"code"`
	URL       string    `dynamodbav:"url"`
	Owner     string    `dynamodbav:"owner"`
	Clicks    int64     `dynamodbav:"clicks"`
	CreatedAt time.Time `dynamodbav:"created_at"`
}

// DayCount is one counter item per link per UTC day.
type DayCount struct {
	SK     string `dynamodbav:"SK"`
	Clicks int64  `dynamodbav:"clicks"`
}

type Store struct {
	db    *dynamodb.Client
	table string
}

func linkPK(code string) string  { return "LINK#" + code }
func userPK(owner string) string { return "USER#" + owner }
func dayKey(t time.Time) string  { return "DAY#" + t.UTC().Format("2006-01-02") }

// CreateTable makes the table with one GSI, on-demand billing.
func (s *Store) CreateTable(ctx context.Context) error {
	str := types.ScalarAttributeTypeS
	_, err := s.db.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName:   aws.String(s.table),
		BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("PK"), AttributeType: str},
			{AttributeName: aws.String("SK"), AttributeType: str},
			{AttributeName: aws.String("GSI1PK"), AttributeType: str},
			{AttributeName: aws.String("GSI1SK"), AttributeType: str},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("PK"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("SK"), KeyType: types.KeyTypeRange},
		},
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{{
			IndexName: aws.String("GSI1"),
			KeySchema: []types.KeySchemaElement{
				{AttributeName: aws.String("GSI1PK"), KeyType: types.KeyTypeHash},
				{AttributeName: aws.String("GSI1SK"), KeyType: types.KeyTypeRange},
			},
			Projection: &types.Projection{
				ProjectionType:   types.ProjectionTypeInclude,
				NonKeyAttributes: []string{"code", "url", "clicks"},
			},
		}},
	})
	if err != nil {
		return err
	}
	return dynamodb.NewTableExistsWaiter(s.db).Wait(ctx,
		&dynamodb.DescribeTableInput{TableName: aws.String(s.table)}, time.Minute)
}

// CreateLink writes the META item, failing if the code is already used.
func (s *Store) CreateLink(ctx context.Context, code, url, owner string, now time.Time) error {
	item, err := attributevalue.MarshalMap(Link{
		PK: linkPK(code), SK: "META",
		GSI1PK: userPK(owner), GSI1SK: now.UTC().Format(time.RFC3339) + "#" + code,
		Type: "link", Code: code, URL: url, Owner: owner, CreatedAt: now.UTC(),
	})
	if err != nil {
		return err
	}
	_, err = s.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(s.table),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(PK)"),
	})
	var ccf *types.ConditionalCheckFailedException
	if errors.As(err, &ccf) {
		return ErrCodeTaken
	}
	return err
}

// Resolve is the hot path: one GetItem, only the url attribute.
func (s *Store) Resolve(ctx context.Context, code string) (string, error) {
	out, err := s.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(s.table),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: linkPK(code)},
			"SK": &types.AttributeValueMemberS{Value: "META"},
		},
		ProjectionExpression:     aws.String("#u"),
		ExpressionAttributeNames: map[string]string{"#u": "url"},
	})
	if err != nil {
		return "", err
	}
	if out.Item == nil {
		return "", ErrNotFound
	}
	var l Link
	if err := attributevalue.UnmarshalMap(out.Item, &l); err != nil {
		return "", err
	}
	return l.URL, nil
}

// AddClicks adds a batch of clicks (shorty already counts them in memory and
// flushes every few seconds) to the link total and to today's counter.
// Both updates go in one transaction so the totals never drift apart.
func (s *Store) AddClicks(ctx context.Context, code string, n int64, now time.Time) error {
	inc := map[string]types.AttributeValue{
		":n": &types.AttributeValueMemberN{Value: fmt.Sprint(n)},
	}
	key := func(sk string) map[string]types.AttributeValue {
		return map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: linkPK(code)},
			"SK": &types.AttributeValueMemberS{Value: sk},
		}
	}
	_, err := s.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{Update: &types.Update{
				TableName:                 aws.String(s.table),
				Key:                       key("META"),
				UpdateExpression:          aws.String("ADD clicks :n"),
				ConditionExpression:       aws.String("attribute_exists(PK)"),
				ExpressionAttributeValues: inc,
			}},
			{Update: &types.Update{
				TableName:                 aws.String(s.table),
				Key:                       key(dayKey(now)),
				UpdateExpression:          aws.String("ADD clicks :n"),
				ExpressionAttributeValues: inc,
			}},
		},
	})
	return err
}

// DailyClicks returns the per-day counters between two dates, inclusive.
func (s *Store) DailyClicks(ctx context.Context, code string, from, to time.Time) ([]DayCount, error) {
	out, err := s.db.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(s.table),
		KeyConditionExpression: aws.String("PK = :pk AND SK BETWEEN :from AND :to"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":   &types.AttributeValueMemberS{Value: linkPK(code)},
			":from": &types.AttributeValueMemberS{Value: dayKey(from)},
			":to":   &types.AttributeValueMemberS{Value: dayKey(to)},
		},
	})
	if err != nil {
		return nil, err
	}
	var days []DayCount
	err = attributevalue.UnmarshalListOfMaps(out.Items, &days)
	return days, err
}

// LinksByOwner lists a user's links, newest first, from the GSI.
func (s *Store) LinksByOwner(ctx context.Context, owner string, limit int32) ([]Link, error) {
	out, err := s.db.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(s.table),
		IndexName:              aws.String("GSI1"),
		KeyConditionExpression: aws.String("GSI1PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: userPK(owner)},
		},
		ScanIndexForward: aws.Bool(false),
		Limit:            aws.Int32(limit),
	})
	if err != nil {
		return nil, err
	}
	var links []Link
	err = attributevalue.UnmarshalListOfMaps(out.Items, &links)
	return links, err
}

// DeleteLink removes the whole item collection: META and every DAY# item.
func (s *Store) DeleteLink(ctx context.Context, code string) (int, error) {
	p := dynamodb.NewQueryPaginator(s.db, &dynamodb.QueryInput{
		TableName:              aws.String(s.table),
		KeyConditionExpression: aws.String("PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: linkPK(code)},
		},
		ProjectionExpression: aws.String("PK, SK"),
	})
	deleted := 0
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return deleted, err
		}
		for start := 0; start < len(page.Items); start += 25 {
			end := min(start+25, len(page.Items))
			var reqs []types.WriteRequest
			for _, it := range page.Items[start:end] {
				reqs = append(reqs, types.WriteRequest{DeleteRequest: &types.DeleteRequest{Key: it}})
			}
			in := map[string][]types.WriteRequest{s.table: reqs}
			for len(in) > 0 {
				out, err := s.db.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{RequestItems: in})
				if err != nil {
					return deleted, err
				}
				in = out.UnprocessedItems
				if len(in) > 0 {
					time.Sleep(200 * time.Millisecond) // throttled, try the rest again
				}
			}
			deleted += end - start
		}
	}
	return deleted, nil
}
