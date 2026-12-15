# Ping Pong Service

本專案是用於測試和學習AWS Lambda,DynamoDB的使用，是如打乒乓球般的回應程式，對此程式ping端點傳送GET請求後，會回傳pong、timestamp、該ip一小時內的請情次數。

## 本地執行方式

安裝相依套件

```bash
pip install -r requirements.txt
```

啟動本地伺服器

```bash
python app.py
```

注意事項：
- 本地執行不調用資料庫，不記數。

## 技術線

使用python:3.15

## 資料庫

AWS DynamoDB

## 線上部屬環境

AWS Lambda

## api規格

request: GET /ping

本地 response:
```plain text
{
  "message": "pong",
  "timestamp": "2026-12-12T12:00:00Z",
  "countPerHour": 3
}
```

aws response:
```plain text
pong,2026-12-12T20:00:53,2/hours
```

## 計數方式

每小時整點計算

## 



