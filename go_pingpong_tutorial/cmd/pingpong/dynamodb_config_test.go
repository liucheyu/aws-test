package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"

	"github.com/liucheyu/go_pingpong_tutorial/internal/pingcounter"
)

func clearDynamoDBEnvironment(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"ENV_MODE", "DYNAMODB_ENDPOINT", "DYNAMODB_TABLE_NAME",
		"AWS_REGION", "AWS_DEFAULT_REGION", "AWS_PROFILE",
		"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN",
		"AWS_ENDPOINT_URL", "AWS_ENDPOINT_URL_DYNAMODB",
	} {
		t.Setenv(name, "")
	}
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(t.TempDir(), "config"))
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(t.TempDir(), "credentials"))
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
}

func TestLocalDynamoDBConfiguration(t *testing.T) {
	clearDynamoDBEnvironment(t)
	t.Setenv("AWS_REGION", "us-east-1")
	t.Setenv("AWS_ACCESS_KEY_ID", "cloudkey")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "cloudsecret")
	db, table, err := newDynamoDBClient(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	options := db.Options()
	if table != "PingCounts" || options.Region != "ap-northeast-3" ||
		aws.ToString(options.BaseEndpoint) != "http://localhost:8000" {
		t.Fatalf("unexpected local configuration: table=%s region=%s endpoint=%s",
			table, options.Region, aws.ToString(options.BaseEndpoint))
	}
	creds, err := options.Credentials.Retrieve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.AccessKeyID != "local" || creds.SecretAccessKey != "local" {
		t.Fatal("local mode did not use local credentials")
	}
}

func TestLocalCustomEndpointReceivesUpdate(t *testing.T) {
	clearDynamoDBEnvironment(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Authorization"), "Credential=local/") {
			t.Error("request was not signed with local credentials")
		}
		var input struct {
			TableName string
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		if input.TableName != "CustomCounts" {
			t.Errorf("table = %q, want CustomCounts", input.TableName)
		}
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		_, _ = w.Write([]byte(`{"Attributes":{"count":{"N":"1"}}}`))
	}))
	defer server.Close()
	t.Setenv("DYNAMODB_ENDPOINT", server.URL)
	t.Setenv("DYNAMODB_TABLE_NAME", "CustomCounts")
	db, table, err := newDynamoDBClient(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	_, err = pingcounter.NewDynamoDBCounter(db, table).Increment(context.Background(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
}

func TestAWSDynamoDBConfiguration(t *testing.T) {
	clearDynamoDBEnvironment(t)
	t.Setenv("ENV_MODE", "aws")
	t.Setenv("AWS_REGION", "us-east-1")
	t.Setenv("AWS_ACCESS_KEY_ID", "testkey")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "testsecret")
	t.Setenv("AWS_ENDPOINT_URL_DYNAMODB", "http://localhost:9999")
	db, table, err := newDynamoDBClient(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	options := db.Options()
	if table != "PingCounts" || options.Region != "us-east-1" || options.BaseEndpoint != nil {
		t.Fatalf("unexpected AWS configuration: table=%s region=%s endpoint=%v",
			table, options.Region, options.BaseEndpoint)
	}
	creds, err := options.Credentials.Retrieve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.AccessKeyID != "testkey" {
		t.Fatal("AWS mode did not use SDK credentials")
	}
}

func TestInvalidDynamoDBConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name, mode, endpoint, table, want string
	}{
		{"unknown mode", "production", "", "", "ENV_MODE"},
		{"invalid endpoint", "local", "not-a-url", "", "DYNAMODB_ENDPOINT"},
		{"endpoint credentials", "local", "http://user:password@localhost:8000", "", "DYNAMODB_ENDPOINT"},
		{"aws with local endpoint", "aws", "http://localhost:8000", "", "DYNAMODB_ENDPOINT"},
		{"aws without region", "aws", "", "", "region"},
		{"invalid table", "local", "", "  ", "DYNAMODB_TABLE_NAME"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearDynamoDBEnvironment(t)
			t.Setenv("ENV_MODE", tc.mode)
			t.Setenv("DYNAMODB_ENDPOINT", tc.endpoint)
			t.Setenv("DYNAMODB_TABLE_NAME", tc.table)
			_, _, err := newDynamoDBClient(context.Background())
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}
