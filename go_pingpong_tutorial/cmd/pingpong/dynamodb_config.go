package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func newDynamoDBClient(ctx context.Context) (*dynamodb.Client, string, error) {
	mode := os.Getenv("ENV_MODE")
	if mode == "" {
		mode = "local"
	}
	endpoint := os.Getenv("DYNAMODB_ENDPOINT")
	tableName := os.Getenv("DYNAMODB_TABLE_NAME")
	if tableName == "" {
		tableName = "PingCounts"
	}
	if strings.TrimSpace(tableName) != tableName {
		return nil, "", fmt.Errorf("DYNAMODB_TABLE_NAME must not contain surrounding whitespace")
	}

	var loadOptions []func(*config.LoadOptions) error
	switch mode {
	case "local":
		if endpoint == "" {
			endpoint = "http://localhost:8000"
		}
		parsed, err := url.Parse(endpoint)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" ||
			parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
			return nil, "", fmt.Errorf("DYNAMODB_ENDPOINT must be an HTTP(S) URL without credentials, query, or fragment")
		}
		// DynamoDB Local 使用佔位憑證，不會使用 AWS 帳號憑證。
		loadOptions = append(loadOptions,
			config.WithRegion("ap-northeast-3"),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("local", "local", "")),
		)
	case "aws":
		if endpoint != "" {
			return nil, "", fmt.Errorf("DYNAMODB_ENDPOINT is only supported in local mode")
		}
	default:
		return nil, "", fmt.Errorf("invalid ENV_MODE %q: must be local or aws", mode)
	}

	cfg, err := config.LoadDefaultConfig(ctx, loadOptions...)
	if err != nil {
		return nil, "", fmt.Errorf("load AWS SDK configuration: %w", err)
	}
	if cfg.Region == "" {
		return nil, "", fmt.Errorf("AWS region is required in aws mode")
	}

	db := dynamodb.NewFromConfig(cfg, func(options *dynamodb.Options) {
		// 覆蓋 SDK 的環境或 profile endpoint，避免 aws 模式誤用本機 endpoint。
		options.BaseEndpoint = nil
		if mode == "local" {
			options.BaseEndpoint = aws.String(endpoint)
		}
	})
	return db, tableName, nil
}
