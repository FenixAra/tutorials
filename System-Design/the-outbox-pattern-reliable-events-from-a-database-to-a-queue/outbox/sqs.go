package outbox

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

// SQSPublisher sends events to an SQS FIFO queue. MessageGroupId keeps the
// events of one order in order; MessageDeduplicationId lets SQS drop a
// resend of the same event within its 5 minute dedupe window.
type SQSPublisher struct {
	Client   *sqs.Client
	QueueURL string // e.g. https://sqs.ap-south-1.amazonaws.com/111122223333/orders.fifo
}

func (p *SQSPublisher) Publish(ctx context.Context, events []Event) error {
	for start := 0; start < len(events); start += 10 { // SQS batch limit is 10
		end := min(start+10, len(events))
		var entries []types.SendMessageBatchRequestEntry
		for i, e := range events[start:end] {
			body, err := json.Marshal(e)
			if err != nil {
				return err
			}
			entries = append(entries, types.SendMessageBatchRequestEntry{
				Id:                     aws.String(fmt.Sprint(i)),
				MessageBody:            aws.String(string(body)),
				MessageGroupId:         aws.String(e.AggregateID),
				MessageDeduplicationId: aws.String(e.ID),
			})
		}
		out, err := p.Client.SendMessageBatch(ctx, &sqs.SendMessageBatchInput{
			QueueUrl: aws.String(p.QueueURL),
			Entries:  entries,
		})
		if err != nil {
			return err
		}
		if len(out.Failed) > 0 {
			// Partial failure: fail the whole batch. The ones that did go
			// out will be sent again, and FIFO dedupe or the consumer drops them.
			return fmt.Errorf("%d of %d messages failed, first: %s",
				len(out.Failed), len(entries), aws.ToString(out.Failed[0].Message))
		}
	}
	return nil
}
