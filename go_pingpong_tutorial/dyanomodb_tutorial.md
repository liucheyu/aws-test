# DynamoDB 使用與資料儲存

本文件說明 DynamoDB 的資料模型、資料型態，以及本專案如何透過 AWS SDK for Go v2 將 `/ping` 的 GET 請求與 `/ws` 收到的文字訊息依小時累計並存入 DynamoDB Local。

本機 Docker 與資料表的初次設定請先參考 [開發環境教學](./tutorial.md) 第 5 節及第 8 節。程式預設連線到 `http://localhost:8000`，使用 region `ap-northeast-3`，並以僅供 DynamoDB Local 使用的測試憑證簽署請求；切換 AWS 的環境變數和憑證設定也請參考第 8 節。

## 1. DynamoDB 的資料模型

DynamoDB 是 NoSQL key-value / document 資料庫，資料由以下層級組成：

1. **Table（資料表）**：存放一組相關資料。
2. **Item（項目）**：資料表中的一筆資料，概念上類似關聯式資料庫的一列。
3. **Attribute（屬性）**：項目中的名稱和值，概念上類似欄位。

每個項目都必須包含符合資料表主鍵結構的 key。主鍵可由 partition key 單獨組成，也可由 partition key 與 sort key 組成。本專案的 `PingCounts` 表只使用 `hour` 作為 String partition key；每個 UTC 小時對應一個項目。

除了主鍵以外，DynamoDB 不要求每個項目都有完全相同的屬性。不同項目可以有不同的非 key 屬性。不過，存取資料時仍應依照常用查詢方式設計主鍵；partition key 決定資料的分佈與主要查詢入口，sort key（若有）則可排序及範圍查詢。

## 2. DynamoDB 資料型態

DynamoDB 將屬性分成 scalar、document 和 set 型態：

| 類別 | DynamoDB 型態 | 說明 | Go SDK 常見表示 |
| --- | --- | --- | --- |
| Scalar | String (`S`) | UTF-8 字串 | `*types.AttributeValueMemberS` |
| Scalar | Number (`N`) | 整數或小數；DynamoDB 傳輸表示為十進位字串 | `*types.AttributeValueMemberN` |
| Scalar | Binary (`B`) | 二進位資料 | `*types.AttributeValueMemberB` |
| Scalar | Boolean (`BOOL`) | 布林值 | `*types.AttributeValueMemberBOOL` |
| Scalar | Null (`NULL`) | 明確的 null 值 | `*types.AttributeValueMemberNULL` |
| Document | Map (`M`) | 具名稱的巢狀屬性集合 | `*types.AttributeValueMemberM` |
| Document | List (`L`) | 有順序的值集合 | `*types.AttributeValueMemberL` |
| Set | String Set (`SS`) | 不重複的字串集合 | `*types.AttributeValueMemberSS` |
| Set | Number Set (`NS`) | 不重複的數字集合 | `*types.AttributeValueMemberNS` |
| Set | Binary Set (`BS`) | 不重複的二進位值集合 | `*types.AttributeValueMemberBS` |

Set 不保證順序，也不能是空集合；若資料需要順序，使用 List。DynamoDB 沒有專用的日期時間型態，日期可依查詢需求存成 ISO 8601 字串（`S`）或 epoch 數字（`N`）。

Go SDK 的低階 DynamoDB API 使用 `types.AttributeValue` 介面代表屬性值，再以具體型態表達實際資料。例如：

```go
map[string]types.AttributeValue{
    "hour":  &types.AttributeValueMemberS{Value: "2026-12-14T08:00:00Z"},
    "count": &types.AttributeValueMemberN{Value: "5"},
}
```

`AttributeValueMemberN.Value` 是字串，即使 DynamoDB 型態是 Number；SDK 會依 AttributeValue 的型態資訊將它當作數字處理。讀取回傳值時，程式需先確認具體型態，再將數字字串轉成 Go 數值。

## 3. 本專案的資料表與項目

資料表名稱預設為 `PingCounts`，可透過 `DYNAMODB_TABLE_NAME` 設定：

| 屬性 | DynamoDB 型態 | 用途 |
| --- | --- | --- |
| `hour` | String (`S`)，partition key | UTC 小時起始時間，例如 `2026-12-14T08:00:00Z` |
| `count` | Number (`N`)，一般屬性 | 該 UTC 小時收到的 GET 請求與 WebSocket 文字訊息總數 |

資料內容概念如下：

```json
{
  "hour": "2026-12-14T08:00:00Z",
  "count": 5
}
```

這是項目的一般 JSON 表示。若使用 DynamoDB low-level API 或 AWS CLI JSON protocol 表示 AttributeValue，會明確標出型態：

```json
{
  "hour": { "S": "2026-12-14T08:00:00Z" },
  "count": { "N": "5" }
}
```

`status`、`message` 和精確到秒的 `timestamp` 是 HTTP/WebSocket 回應欄位，目前不會寫入 DynamoDB。每小時只保留一筆累計項目；程式沒有設定 TTL 或自動刪除，因此舊小時的項目會持續保留。

## 4. REST 與 WebSocket 如何寫入及取得計數

`/ping` 每次收到 GET，或 `/ws` 每次收到文字訊息，都會呼叫 `internal/pingcounter/dynamodb.go` 的共用計數器；計數器使用 `dynamodb.UpdateItem` 更新目前小時的項目：

1. 取得目前 UTC 時間並截斷到小時，作為 `hour` partition key。
2. 以 `UpdateExpression` 的 `ADD` 將 `count` 加 1。
3. 使用 `ReturnValuesUpdatedNew` 要求 DynamoDB 回傳更新後的屬性。
4. 從回傳的 `count` 取得數字，放入 HTTP 或 WebSocket JSON 回應的 `countPerHour`。

更新運算式中的 `#count` 和 `:increment` 是 expression placeholder，分別由 `ExpressionAttributeNames` 和 `ExpressionAttributeValues` 對應到真實屬性名稱與值：

```go
UpdateExpression: aws.String("ADD #count :increment"),
ExpressionAttributeNames: map[string]string{
    "#count": "count",
},
ExpressionAttributeValues: map[string]types.AttributeValue{
    ":increment": &types.AttributeValueMemberN{Value: "1"},
},
ReturnValues: types.ReturnValueUpdatedNew,
```

`UpdateItem` 可以建立或更新項目。若該小時的項目或 `count` 屬性尚不存在，這次 `ADD` 會建立項目並以 1 作為起始值；之後每次成功的資料庫更新再加 1。`ADD` 由 DynamoDB 在單次更新中執行，不需要先讀取、在 Go 中加一，再寫回，因此多個併發請求不會因相同舊值而互相覆蓋。

目前每個小時只有一個 counter key，適合本機教學與低流量情境。高併發的正式服務可能讓大量寫入集中在同一個 key，屆時應評估分片計數器等設計，並在讀取時彙總。

## 5. 檢視本地儲存的資料

先依 [開發環境教學](./tutorial.md) 設定本地測試憑證，啟動 DynamoDB Local，並建立 `PingCounts` 表。請在同一個設定了測試憑證的專用終端機執行 AWS CLI；每次指令都指定 endpoint 和 region，避免誤連 AWS：

```sh
aws dynamodb scan --table-name PingCounts --endpoint-url http://localhost:8000 --region ap-northeast-3
```

也可以從 AWS CLI 的 `Items` 結果確認 `hour` 與 `count` 的型態。`Scan` 會讀取整個資料表，適合本地少量教學資料；大型資料表應使用符合 key 設計的 `GetItem` 或 `Query`，避免把 `Scan` 當成一般查詢方式。

## 6. DynamoDB Local 的檔案與持久化

本專案的 Docker 指令使用 `-sharedDb`，DynamoDB Local 會將資料寫入單一的 `shared-local-instance.db` 檔案。未指定 `-dbPath` 時，資料庫檔案寫在容器的目前目錄：

- `docker stop` 再 `docker start` 同一個容器：容器檔案仍在，資料會保留。
- 移除容器：容器可寫入層及其中的資料檔案會一起刪除。
- 目前指令沒有掛載主機目錄，因此資料不會獨立保存在 workspace。

若希望刪除或重建容器後仍保留本機資料，需要將主機資料目錄掛載到容器，並以 `-dbPath` 指向掛載後的容器路徑。備份或刪除資料前，先確認該目錄只包含本專案的測試資料。

DynamoDB Local 適用於開發及測試，不提供 DynamoDB 雲端服務的可用性、擴展及耐久性保證；不要將容器內的本地檔案當成正式環境備份。更多本地版本行為請參考 [DynamoDB Local 使用說明](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DynamoDBLocal.UsageNotes.html)，完整型態定義請參考 [DynamoDB 資料型態文件](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.NamingRulesDataTypes.html)。