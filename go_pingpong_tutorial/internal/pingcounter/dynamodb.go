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

// const 宣告編譯時固定的值；未指定型別時，Go 會依右側常數值推斷。
const tableName = "PingCounts"

type dynamoDBAPI interface {
	UpdateItem(
		context.Context,
		*dynamodb.UpdateItemInput,
		...func(*dynamodb.Options),
	) (*dynamodb.UpdateItemOutput, error)
}

// 之所以要額外宣告 interface，是為了方便在測試時使用 mock 或 fake 取代實際的 DynamoDB client。
type DynamoDBCounter struct {
	client dynamoDBAPI
}

func NewDynamoDBCounter(client *dynamodb.Client) *DynamoDBCounter {
	return &DynamoDBCounter{client: client}
}

func (c *DynamoDBCounter) Increment(ctx context.Context, at time.Time) (int64, error) {
	hour := at.UTC().Truncate(time.Hour).Format(time.RFC3339)
	// 複合字面值可初始化 struct 與 map；map 的 key/value 型別分別寫在方括號與後方。
	output, err := c.client.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: aws.String(tableName),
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

	// strconv.ParseInt 將字串轉成整數；10 表示十進位，64 表示 int64。
	count, err := strconv.ParseInt(countAttribute.Value, 10, 64)
	if err != nil {
		// fmt.Errorf 的 %w 會包裝原始錯誤，讓呼叫端仍可用 errors.Is 判斷錯誤來源。
		return 0, fmt.Errorf("parse DynamoDB ping count %q: %w", countAttribute.Value, err)
	}
	return count, nil
}
