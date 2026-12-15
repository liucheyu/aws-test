# AWS SAM 使用手冊

## 1. SAM 是什麼

AWS SAM（Serverless Application Model）是一套用於定義和部署無伺服器應用程式的 AWS 框架。它以簡化版的 CloudFormation 語法描述 Lambda、API Gateway、DynamoDB 等資源。

本專案可用 SAM 在單一模板中定義：

- Lambda 函式
- API Gateway 路由
- DynamoDB 資料表
- Lambda IAM 權限
- 環境變數

## 2. 與 CloudFormation 的關係

SAM 在部署前會把簡化語法轉換為 AWS CloudFormation 資源。因此：

- 部署是由 CloudFormation 執行的
- 資源變更可被追蹤與回溯
- 可透過 stack output取得 API 端點
- 可使用 CloudFormation 更新或刪除整套資源

## 3. 建議專案結構

```text
pingpong-service/
├── template.yaml
├── src/
│   └── app.py
├── tests/
├── requirements.txt
└── README.md
```

初期可將 Lambda 主程式放在 `src/app.py`。

## 4. 基本 template.yaml 範例

```yaml
AWSTemplateFormatVersion: '2010-09-09'
Transform: AWS::Serverless-2016-10-31
Description: Ping Pong Serverless Service

Globals:
  Function:
    Runtime: python3.12
    Timeout: 10
    MemorySize: 128

Resources:
  PingFunction:
    Type: AWS::Serverless::Function
    Properties:
      Handler: app.lambda_handler
      CodeUri: src/
      Environment:
        Variables:
          TABLE_NAME: PingRequestCounts
      Events:
        PingApi:
          Type: Api
          Properties:
            Path: /ping
            Method: get

  PingTable:
    Type: AWS::Serverless::SimpleTable
    Properties:
      TableName: PingRequestCounts
      PrimaryKey:
        Name: ipAddress
        Type: String

Outputs:
  ApiEndpoint:
    Value: !Sub "https://${ServerlessRestApi}.execute-api.${AWS::Region}.amazonaws.com/Prod/ping"
```

這只是起始範例。複合主鍵及較完整設定需改成 `AWS::DynamoDB::Table`。

## 5. 常用命令

安裝 SAM CLI 後，可使用：

```bash
sam validate
sam build
sam local start-api
sam deploy --guided
sam delete
```

注意：本機安裝 Python 套件可能需要在建置前更新 `requirements.txt`。

## 6. 部署流程

1. 執行 `sam validate`確認模板語法。
2. 執行 `sam build`建立可部署套件。
3. 執行 `sam deploy --guided`進行首次部署。
4. 回答 stack name、AWS Region、IAM確認等問題。
5. 部署後記錄 CloudFormation Outputs。
6. 後續使用 `sam deploy`更新。

## 7. IAM 權限

SAM 可使用政策模板產生常見權限，例如：

```yaml
Policies:
  - DynamoDBCrudPolicy:
      TableName: PingRequestCounts
```

初期可以使用便捷政策模板，但正式環境建議再將權限收縮至只允許必要的資料表及動作。

## 8. 本地測試

```bash
sam local start-api
curl http://127.0.0.1:3000/ping
```

本地執行仍可能需要 AWS 認證才能存取 DynamoDB，因此不要把金鑰寫入程式或模板。

## 9. 常見問題

- **SAM CLI 未安裝或版本過舊**
- **template.yaml 的 YAML縮排錯誤**
- **Handler 路徑與程式檔案不符**
- **DynamoDB 權限未授予**
- **IAM變更需要 CloudFormation確認**
- **部署後找不到 API URL**：查看 stack Outputs

## 10. SAM 的適用場景

適合：

- AWS 原生無伺服器應用
- Lambda、API Gateway、DynamoDB 為主要資源
- 使用 CloudFormation 的團隊
- 希望快速本地除錯及部署

不一定適合：

- 已完整採用其他 IaC工具
- 需要大量自訂非 AWS資源
- 團隊不想依賴 CloudFormation
