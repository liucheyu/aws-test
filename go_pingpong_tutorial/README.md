# PingPong回音測試(使用GO)

## 概要

此專案主要功能是做PingPong回音，所謂PingPong程式，是當由網頁等client端做了一個請求Ping或是送出一段訊息，伺服器會回應Pong或是回應同樣的訊息。此回音程式使用兩種方式做呼叫以及回應。

1. http RESTful api: 呼叫ping端點後，回應pong
2. Websocket兩種方式: 使用websocket連線，送出訊息後，回應同樣訊息

## 啟動方式

- 本地端啟動
```shell

go run ./cmd/pingpong

```

- 打包
windows
```
# windows打包時需先執行
$env:GOOS = "linux"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"

go build -o pingpong-linux-amd64 .\cmd\pingpong
```

linux
````
go build -o pingpong-linux-amd64 .\cmd\pingpong
```

- RESTfull api測試
```
curl http://127.0.0.1:8081/ping
```

- websocket測試
```
node .\client_test\client.js
```

## role配置(EC2用)
### 新增IAM Role

SSM指令:
amazon可用的policy:
- AmazonSSMManagedInstanceCore

存取DynamoDB特定table最小權限的自訂policy:
把<dynamodb arn>置換為當前在用的。

PingPongDynamoDBUpdate
```
{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Action": "dynamodb:UpdateItem",
            "Resource": "<dynamodb arn>:table/PingCounts"
        }
    ]
}
```

存取S3特定bucket的自訂policy:
把<bucket>置換為當前在用的。
PingPongS3-GetObject
```
{
    "Version": "2012-10-17",
    "Statement": [
        {
            "Effect": "Allow",
            "Action": "s3:GetObject",
            "Resource": "arn:aws:s3:::<bucket>/go/releases/*"
        }
    ]
}
```