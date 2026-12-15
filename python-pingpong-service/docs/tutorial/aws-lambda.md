# AWS Lambda 使用手冊

## 1. Lambda 是什麼

AWS Lambda 是一項無伺服器（Serverless）運算服務。你只需上傳程式碼並設定觸發來源，AWS 會負責伺服器建立、擴充、容器執行與維運。

對本專案而言，Lambda 可以接收來自 API Gateway 的 HTTP 請求，執行 Python 程式，查詢或更新 DynamoDB，最後回傳 JSON 結果。

## 2. 核心概念

- **Function**：一個可執行的程式單元。
- **Runtime**：執行環境，例如 Python 3.12。
- **Handler**：Lambda 開始執行的函式，例如 `lambda_handler(event, context)`。
- **Event**：觸發 Lambda 時傳入的資料。
- **IAM Role**：Lambda 可使用哪些其他 AWS 服務及資源。
- **Timeout**：函式允許執行的最長時間。
- **Memory**：配置記憶體，同時也可能影響運算效能。
- **Cold Start**：首次執行或閒置後重新建立執行環境的啟動時間。
- **Environment Variable**：執行時使用的設定值，例如資料表名稱。

## 3. Python Handler 範例

```python
import json


def lambda_handler(event, context):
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

若由 REST API Gateway 或 HTTP API 呼叫，通常需要在回傳值中提供 `statusCode`、`headers` 與 `body`。

## 4. API Gateway 傳入資料

API Gateway 可將 HTTP 請求轉換成類似以下的 event：

```json
{
  "httpMethod": "GET",
  "path": "/ping",
  "headers": {},
  "requestContext": {
    "identity": {
      "sourceIp": "203.0.113.10"
    }
  }
}
```

實際格式取決於 API Gateway 類型及版本；開發時應先列印或記錄事件結構，再設計解析邏輯。

## 5. 權限設定

Lambda 預設只能執行基本的日誌功能，若要存取 DynamoDB，需要綁定具有適當權限的 IAM Role。

本專案最小權限通常會包含：

- 寫入 CloudWatch Logs
- 對指定 DynamoDB 資料表執行讀取或更新操作
- 不應使用 `AdministratorAccess` 或 `DynamoDB:*`

範例原則：只授權必要的資料表 ARN、必要的動作與必要的環境。

## 6. 部署方式

常見方式有：

- AWS Console 手動建立：適合初學與測試
- AWS SAM：適合以模板管理 Lambda、API Gateway、DynamoDB
- Serverless Framework：適合使用其既有插件與命令列流程
- AWS CDK：適合以程式語言定義雲端資源
- Terraform：適合建立跨雲或大型基礎設施設定

本專案推薦先使用 AWS SAM，因為它與 AWS Lambda 生態整合度高且相對簡單。

## 7. 本地開發建議

1. 使用虛擬環境：`python3 -m venv .venv`
2. 安裝依賴：`pip install boto3`，測試工具另行安裝
3. 安裝 AWS SAM CLI 以進行本地啟動與測試
4. 設定 AWS 認證：可使用 AWS CLI 的 profile，避免在程式中硬編碼金鑰
5. 測試時模擬 API Gateway event，而不是直接依賴雲端環境

## 8. 常見問題

- **Timeout**：資料庫操作或網路呼叫未完成。
- **Cold Start**：套件過大、記憇體或啟動次數造成延遲。
- **權限不足**：IAM Role 缺少 DynamoDB 或 CloudWatch 權限。
- **環境變數遺漏**：例如資料表名稱未設定。
- **錯誤回傳格式**：未正確設定 JSON 或 `statusCode`。

## 9. 使用原則

- Handler 應保持小而專注。
- 共用 boto3 client 放在 handler 外部可重複使用連線。
- 儘量由環境變數提供資料表名稱、區域及設定。
- 詳細例外應記錄至 CloudWatch Logs。
- 不應在回傳內容或日誌中洩漏 AWS 金鑰與個資。
