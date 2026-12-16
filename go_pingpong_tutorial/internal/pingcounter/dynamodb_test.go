package pingcounter

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type fakeDynamoDB struct {
	input  *dynamodb.UpdateItemInput
	output *dynamodb.UpdateItemOutput
	err    error
}

func (f *fakeDynamoDB) UpdateItem(
	_ context.Context,
	input *dynamodb.UpdateItemInput,
	_ ...func(*dynamodb.Options),
) (*dynamodb.UpdateItemOutput, error) {
	f.input = input
	return f.output, f.err
}

func TestIncrementUsesUTCPartitionKeyAndAddsOne(t *testing.T) {
	db := &fakeDynamoDB{
		output: &dynamodb.UpdateItemOutput{
			Attributes: map[string]types.AttributeValue{
				"count": &types.AttributeValueMemberN{Value: "6"},
			},
		},
	}
	counter := &DynamoDBCounter{client: db, tableName: "CustomPingCounts"}
	localTime := time.Date(2026, 12, 14, 17, 45, 0, 0, time.FixedZone("UTC+9", 9*60*60))

	count, err := counter.Increment(context.Background(), localTime)
	if err != nil {
		t.Fatalf("increment count: %v", err)
	}
	if count != 6 {
		t.Fatalf("count = %d, want 6", count)
	}
	if db.input.TableName == nil || *db.input.TableName != "CustomPingCounts" {
		t.Fatalf("table name = %v, want CustomPingCounts", db.input.TableName)
	}
	hour, ok := db.input.Key["hour"].(*types.AttributeValueMemberS)
	if !ok || hour.Value != "2026-12-14T08:00:00Z" {
		t.Fatalf("hour key = %v, want 2026-12-14T08:00:00Z", hour)
	}
	if got := db.input.UpdateExpression; got == nil || *got != "ADD #count :increment" {
		t.Fatalf("update expression = %v, want atomic increment", got)
	}
}

func TestIncrementReturnsDynamoDBError(t *testing.T) {
	wantErr := errors.New("DynamoDB unavailable")
	counter := &DynamoDBCounter{client: &fakeDynamoDB{err: wantErr}}

	if _, err := counter.Increment(context.Background(), time.Now()); !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want wrapped %v", err, wantErr)
	}
}
