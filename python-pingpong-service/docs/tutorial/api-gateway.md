# Amazon API Gateway 使用手冊

## 1. API Gateway 是什麼

Amazon API Gateway 是將 HTTP、REST、WebSocket 等 API 發佈到網際網路的 AWS 服務。對本專案而言，它負責接收瀏覽器或客戶端的 `GET` 請求，再將請求轉交給 Lambda。

基本流程：

```text
客戶端 -> API Gateway -> Lambda -> DynamoDB
                         <- JSON 回應 <-
```

## 2. 主要 API 類型

### HTTP API

- 設定簡單
- 延遲較低
- 成本通常較 REST API 低
- 適合一般 REST 類型請求

### REST API

- 功能較完整
- 支援請求驗證、模型、mapping template 等進階功能
- 適合複雜 API 或既有需求

本 Ping Pong 專案若只需簡單的 `GET /ping`，HTTP API 通常是更適合的起點。

## 3. 路由與方法

建議最初實作：

- Method：`GET`
- Path：`/ping`
- Integration：Lambda

例如：

```text
GET /ping
```

回傳：

```json
{
  "message": "pong",
  "timestamp": "2026-12-12T12:00:00Z",
  "ipRequestCount": 3
}
```

欄位名稱應在正式規格中固定，不建議對應需求再隨意修改。

## 4. 取得來源 IP

HTTP API 常見位置：

- `event["requestContext"]["http"]["sourceIp"]`

REST API 常見位置：

- `event["requestContext"]["identity"]["sourceIp"]`

實際欄位取決於 API 類型與事件格式。本專案應先確認部署的 API 類型，再撰寫解析程式。

若使用代理或 CloudFront，來源 IP 不一定代表使用者直接連線位址，可能需要額外定義可信來源與代理處理規則。

## 5. Lambda Proxy Integration

使用 Lambda Proxy Integration 時，API Gateway會將請求轉成 event，並將 Lambda 回傳值直接視為 HTTP 回應。

Lambda 回傳範例：

```python
return {
    "statusCode": 200,
    "headers": {
        "Content-Type": "application/json"
    },
    "body": json.dumps({
        "message": "pong"
    })
}
```

若回傳未序列化的 Python dictionary，API Gateway 不一定能正確處理，因此 `body` 通常應使用 JSON 字串。

## 6. CORS

若前端網頁與 API 網域不同，需要設定 CORS。`GET /ping` 最小設定通常包括：

- `Access-Control-Allow-Origin`
- `Access-Control-Allow-Headers`
- `Access-Control-Allow-Methods`

若只是由 Postman、CLI 或伺服器呼叫，不一定需要 CORS，但瀏覽器前端通常需要。

## 7. 節流與安全性

可考慮：

- API Gateway 預設節流與並發限制
- AWS WAF
- Cognito 或自訂授權
- API Key 與 Usage Plan
- 只允許必要的來源或方法

本專案若是公開服務，至少應設定合理節流，避免單一 IP 或用戶大量呼叫造成 DynamoDB 費用或 Lambda負載升高。

## 8. 錯誤處理

建議明確區分：

- `200 OK`：正常回傳
- `400 Bad Request`：參數錯誤
- `404 Not Found`：路徑不存在
- `429 Too Many Requests`：超過流量限制
- `500 Internal Server Error`：伺服器或資料庫失敗

回傳格式也應保持一致，例如：

```json
{
  "error": "internal_error",
  "message": "服務暫時無法處理請求"
}
```

## 9. 本地測試

- 使用 AWS SAM CLI 模擬 HTTP API
- 使用 Postman 或 `curl`呼叫實際或本地端點
- 在 Lambda 記錄接收到的來源 IP 欄位
- 測試正常回應、DynamoDB失敗及例外格式

## 10. 常見問題

- **404**：路徑或 HTTP 方法未設定。
- **403**：IAM、授權或 API Key 設定錯誤。
- **502**：Lambda 回傳格式或序列化錯誤。
- **Timeout**：整體整合鏈路執行時間過長。
- **CORS error**：瀏覽器端有跨來源限制，但伺服器回應未設定允許標頭。
