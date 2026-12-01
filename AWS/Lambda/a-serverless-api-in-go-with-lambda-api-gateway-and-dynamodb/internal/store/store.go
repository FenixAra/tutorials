// Package store keeps shorty's links in one DynamoDB table.
// Keys follow the single-table model: PK = "LINK#<code>", SK = "META".
package store

import (
	"context"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

var (
	ErrNotFound  = errors.New("link not found")
	ErrCodeTaken = errors.New("code already taken")
)

// Link is the META item of a link.
type Link struct {
	PK        string    `dynamodbav:"PK"`
	SK        string    `dynamodbav:"SK"`
	Code      string    `dynamodbav:"code"`
	URL       string    `dynamodbav:"url"`
	Clicks    int64     `dynamodbav:"clicks"`
	CreatedAt time.Time `dynamodbav:"created_at"`
}

// API is the part of the DynamoDB client we use, so tests can swap it.
type API interface {
	PutItem(context.Context, *dynamodb.PutItemInput, ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
	GetItem(context.Context, *dynamodb.GetItemInput, ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	UpdateItem(context.Context, *dynamodb.UpdateItemInput, ...func(*dynamodb.Options)) (*dynamodb.UpdateItemOutput, error)
	DeleteItem(context.Context, *dynamodb.DeleteItemInput, ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error)
}

type Store struct {
	db    API
	table string
}

func New(db API, table string) *Store { return &Store{db: db, table: table} }

func key(code string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"PK": &types.AttributeValueMemberS{Value: "LINK#" + code},
		"SK": &types.AttributeValueMemberS{Value: "META"},
	}
}

func isConditionFailed(err error) bool {
	var ccf *types.ConditionalCheckFailedException
	return errors.As(err, &ccf)
}

// Create writes a new link and fails with ErrCodeTaken if the code exists.
func (s *Store) Create(ctx context.Context, code, url string, now time.Time) (Link, error) {
	l := Link{PK: "LINK#" + code, SK: "META", Code: code, URL: url, CreatedAt: now.UTC()}
	item, err := attributevalue.MarshalMap(l)
	if err != nil {
		return Link{}, err
	}
	_, err = s.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(s.table),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(PK)"),
	})
	if isConditionFailed(err) {
		return Link{}, ErrCodeTaken
	}
	return l, err
}

// Get reads a link with its click count.
func (s *Store) Get(ctx context.Context, code string) (Link, error) {
	out, err := s.db.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(s.table),
		Key:       key(code),
	})
	if err != nil {
		return Link{}, err
	}
	if out.Item == nil {
		return Link{}, ErrNotFound
	}
	var l Link
	err = attributevalue.UnmarshalMap(out.Item, &l)
	return l, err
}

// Resolve counts a click and returns the long URL in one UpdateItem call.
// The condition stops it from creating an item for an unknown code.
func (s *Store) Resolve(ctx context.Context, code string) (string, error) {
	out, err := s.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName:           aws.String(s.table),
		Key:                 key(code),
		UpdateExpression:    aws.String("ADD clicks :one"),
		ConditionExpression: aws.String("attribute_exists(PK)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":one": &types.AttributeValueMemberN{Value: "1"},
		},
		ReturnValues: types.ReturnValueAllNew,
	})
	if isConditionFailed(err) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	u, ok := out.Attributes["url"].(*types.AttributeValueMemberS)
	if !ok {
		return "", errors.New("link item has no url")
	}
	return u.Value, nil
}

// Delete removes a link, ErrNotFound if there was none.
func (s *Store) Delete(ctx context.Context, code string) error {
	_, err := s.db.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName:           aws.String(s.table),
		Key:                 key(code),
		ConditionExpression: aws.String("attribute_exists(PK)"),
	})
	if isConditionFailed(err) {
		return ErrNotFound
	}
	return err
}
