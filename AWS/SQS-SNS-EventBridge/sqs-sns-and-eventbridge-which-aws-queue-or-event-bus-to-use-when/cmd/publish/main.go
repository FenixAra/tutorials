// Command publish sends one message each way: to an SQS queue, to an SNS
// topic and to an EventBridge bus.
//
//	QUEUE_URL=... TOPIC_ARN=... BUS_NAME=shorty go run ./cmd/publish
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	ebtypes "github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	snstypes "github.com/aws/aws-sdk-go-v2/service/sns/types"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// 1. SQS: a job for exactly one consumer.
	click, _ := json.Marshal(map[string]any{"code": "golang", "at": time.Now().UTC()})
	sq, err := sqs.NewFromConfig(cfg).SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:    aws.String(os.Getenv("QUEUE_URL")),
		MessageBody: aws.String(string(click)),
	})
	if err != nil {
		log.Fatal("sqs: ", err)
	}
	fmt.Println("sqs message", aws.ToString(sq.MessageId))

	// 2. SNS: one event, every subscriber gets a copy.
	created, _ := json.Marshal(map[string]string{"code": "golang", "url": "https://go.dev/"})
	sn, err := sns.NewFromConfig(cfg).Publish(ctx, &sns.PublishInput{
		TopicArn: aws.String(os.Getenv("TOPIC_ARN")),
		Message:  aws.String(string(created)),
		MessageAttributes: map[string]snstypes.MessageAttributeValue{
			"origin": {DataType: aws.String("String"), StringValue: aws.String("admin")},
		},
	})
	if err != nil {
		log.Fatal("sns: ", err)
	}
	fmt.Println("sns message", aws.ToString(sn.MessageId))

	// 3. EventBridge: an event on a bus; rules decide who gets it.
	deleted, _ := json.Marshal(map[string]string{"code": "golang"})
	eb, err := eventbridge.NewFromConfig(cfg).PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{{
			EventBusName: aws.String(os.Getenv("BUS_NAME")),
			Source:       aws.String("shorty.links"),
			DetailType:   aws.String("link.deleted"),
			Detail:       aws.String(string(deleted)),
		}},
	})
	if err != nil {
		log.Fatal("eventbridge: ", err)
	}
	// PutEvents can partly fail without returning an error.
	if eb.FailedEntryCount > 0 {
		log.Fatalf("eventbridge: %d entries failed: %s", eb.FailedEntryCount, aws.ToString(eb.Entries[0].ErrorMessage))
	}
	fmt.Println("event", aws.ToString(eb.Entries[0].EventId))
}
