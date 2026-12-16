package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/liucheyu/go_pingpong_tutorial/internal/httpapi"
	"github.com/liucheyu/go_pingpong_tutorial/internal/pingcounter"
)

func main() {
	db, tableName, err := newDynamoDBClient(context.Background())
	if err != nil {
		log.Fatalf("configure DynamoDB: %v", err)
	}
	counter := pingcounter.NewDynamoDBCounter(db, tableName)

	host := "127.0.0.1"
	port := "8081"
	mode := os.Getenv("ENV_MODE")

	if mode == "aws" {
		port = "8080"
	}

	url := host + ":" + port

	log.Println("HTTP and WebSocket server listening on", url)
	if err := http.ListenAndServe(url, httpapi.NewHandler(counter)); err != nil {
		log.Fatalf("start HTTP server: %v", err)
	}
}
