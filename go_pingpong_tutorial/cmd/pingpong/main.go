package main

import (
	"context"
	"log"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/liucheyu/go_pingpong_tutorial/internal/httpapi"
	"github.com/liucheyu/go_pingpong_tutorial/internal/pingcounter"
)

// Go 函式以 func 宣告；在 package main 中，無參數、無回傳值的 main 是程式進入點。
func main() {
	// := 是短變數宣告，會依右側結果推斷型別；函式可用多個回傳值接收結果與 error。
	cfg, err := config.LoadDefaultConfig(
		context.Background(),
		config.WithRegion("ap-northeast-3"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("local", "local", "")),
	)
	// Go 以 error 作為一般錯誤回傳值；呼叫端用 if 明確檢查，而非依賴例外機制。
	if err != nil {
		log.Fatalf("load AWS SDK configuration: %v", err)
	}

	// 匿名函式可以直接作為值傳入；這是帶參數的 callback 寫法。
	db := dynamodb.NewFromConfig(cfg, func(options *dynamodb.Options) {
		options.BaseEndpoint = aws.String("http://localhost:8000")
	})
	counter := pingcounter.NewDynamoDBCounter(db)

	log.Println("HTTP and WebSocket server listening on http://127.0.0.1:8081")
	// if 可先執行簡短宣告；這裡的 err 只在此 if 及其區塊內有效。
	if err := http.ListenAndServe("127.0.0.1:8081", httpapi.NewHandler(counter)); err != nil {
		log.Fatalf("start HTTP server: %v", err)
	}
}
