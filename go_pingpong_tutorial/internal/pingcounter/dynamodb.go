package pingcounter

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type dynamoDBAPI interface {
	UpdateItem(
		context.Context,
		*dynamodb.UpdateItemInput,
		...func(*dynamodb.Options),
	) (*dynamodb.UpdateItemOutput, error)
}

// 縮小 client 介面，讓測試可用 fake 取代實際 DynamoDB client。
type DynamoDBCounter struct {
	client    dynamoDBAPI
	tableName string
}

func NewDynamoDBCounter(client *dynamodb.Client, tableName string) *DynamoDBCounter {
	return &DynamoDBCounter{client: client, tableName: tableName}
}

func (c *DynamoDBCounter) Increment(ctx context.Context, at time.Time) (int64, error) {
	hour := at.UTC().Truncate(time.Hour).Format(time.RFC3339)
	// 使用 DynamoDB 原子 ADD，避免同一 UTC 小時的並行請求互相覆蓋計數。
	output, err := c.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(c.tableName),
		Key: map[string]types.AttributeValue{
			"hour": &types.AttributeValueMemberS{Value: hour},
		},
		UpdateExpression: aws.String("ADD #count :increment"),
		ExpressionAttributeNames: map[string]string{
			"#count": "count",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":increment": &types.AttributeValueMemberN{Value: "1"},
		},
		ReturnValues: types.ReturnValueUpdatedNew,
	})
	if err != nil {
		return 0, fmt.Errorf("increment DynamoDB ping count: %w", err)
	}
	if output == nil {
		return 0, errors.New("DynamoDB returned an empty update response")
	}

	countAttribute, ok := output.Attributes["count"].(*types.AttributeValueMemberN)
	if !ok {
		return 0, errors.New("DynamoDB update response has no numeric count")
	}

	// 使用更新操作直接回傳的新計數，避免額外讀取。
	count, err := strconv.ParseInt(countAttribute.Value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse DynamoDB ping count %q: %w", countAttribute.Value, err)
	}
	return count, nil
}
