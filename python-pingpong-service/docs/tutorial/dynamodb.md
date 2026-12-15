# Amazon DynamoDB 使用手冊

## 1. DynamoDB 是什麼

Amazon DynamoDB 是 AWS提供的完全託管式 NoSQL Key-Value / Document 資料庫。它無須自行管理伺服器，並可依需求自動擴充讀寫容量。

本專案可使用 DynamoDB 記錄每個 IP 在指定時間區間內的請求次數。

## 2. 核心概念

- **Table**：資料表。
- **Item**：一筆資料，類似資料庫中的一列。
- **Partition Key**：主要分區鍵，也稱 Hash Key。
- **Sort Key**：排序鍵，也稱 Range Key；可與 Partition Key組成複合主鍵。
- **Primary Key**：每個 Item 的唯一識別。
- **TTL**：可設定過期時間，讓 DynamoDB 自動刪除過期 Item。
- **On-Demand**：依實際請求量計費。
- **Provisioned**：預先設定讀寫容量單位。

## 3. 本專案建議資料模型

最簡單的滾動時間區間模型：

```text
Table：PingRequestCounts
Partition Key：ipAddress（String）
Sort Key：hourBucket（String）
count：Number
expiresAt：Number
```

範例：

```json
{
  "ipAddress": "203.0.113.10",
  "hourBucket": "2026-12-12T12",
  "count": 3,
  "expiresAt": 1799808000
}
```

另一種設計是只保留每個 IP 的目前計數及時間起點，由程式判斷是否屬於同一小時。

設計前需先決定：

- 滾動一小時或整點區間
- 一小時後是否繼續保留歷史
- 是否支援高併發原子更新
- 是否需要各類統計欄位

## 4. 原子計數更新

多個 Lambda 呼叫可能同時更新同一筆資料。使用 DynamoDB UpdateItem 的 `ADD` 可避免直接讀取後寫入造成的競爭：

```python
from decimal import Decimal


def increment_count(table, ip_address, hour_bucket, ttl):
    return table.update_item(
        Key={
            "ipAddress": ip_address,
            "hourBucket": hour_bucket
        },
        UpdateExpression="SET expiresAt = if_not_exists(expiresAt, :ttl) ADD #count :one",
        ExpressionAttributeNames={
            "#count": "count"
        },
        ExpressionAttributeValues={
            ":one": 1,
            ":ttl": ttl
        },
        ReturnValues="UPDATED_NEW"
    )
```

注意：DynamoDB 的 Number 會由 boto3的 Resource API 自動轉換為 Python numeric 類型。

## 5. TTL 設定

TTL 欄位必須是 Unix Epoch 秒數。例如：

```python
import time

expires_at = int(time.time()) + 24 * 60 * 60
```

TTL 刪除不是立即執行，過期資料可能仍短暫存在，因此程式不應直接假設 TTL 已實際刪除。

若使用整點區間，可讓過期時間設定為下一個小時區間結束後再加緩衍時間。

## 6. boto3 存取模式

資源模式較適合一般開發：

```python
import boto3

TABLE_NAME = "PingRequestCounts"
dynamodb = boto3.resource("dynamodb")
table = dynamodb.Table(TABLE_NAME)
```

低階 client 可提供更細緻控制，但程式通常較冗長。

## 7. IAM 權限

最小權限只應授予必要資料表，例如：

- `dynamodb:GetItem`
- `dynamodb:PutItem`
- `dynamodb:UpdateItem`

若只需要更新計數且讀取 `UPDATED_NEW` 回傳，通常不需要 `Scan` 或 `GetItem`。DynamoDB 結合條件運算可降低成本與風險。

絕對不要授予：

- `dynamodb:*`
- `*:*`
- 不相關資料表的權限

## 8. 容量與成本

單機率不確定時建議先使用 On-Demand；流量穩定且可預測時再評估 Provisioned。

成本主要受以下因素影響：

- 每次讀取或寫入
- 儲存空間
- 跨區域複寫
- 全域次要索引

本專案初期不應建立不必要的 Global Secondary Index。

## 9. 常見資料設計陷阱

- 使用所有使用者共用單一熱點 Partition Key
- 為每次請求建立新 Item，導致資料持續膨脹
- 沒有 TTL，導致舊資料無限累積
- 在程式中使用讀取後覆寫，無法安全處理高併發
- 將時區不同的時間字串混用
- 對所有資料執行 `Scan`

## 10. 建議驗證項目

- 同一 IP 同一小時區間是否累加
- 不同 IP 是否互相隔離
- 超過一小時後是否建立新區間
- 同時發出多個請求時是否正確累加
- DynamoDB不可用時是否回傳可預期錯誤
