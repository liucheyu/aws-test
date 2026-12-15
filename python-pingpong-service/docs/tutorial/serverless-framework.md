# Serverless Framework 使用手冊

## 1. Serverless Framework 是什麼

Serverless Framework 是第三方的無伺服器部署工具，用設定檔描述雲端函式、API、資料表及IAM權限。雖然可支援多雲，但本手冊聚焦在 AWS。

核心設定通常位於：

```text
serverless.yml
```

## 2. 與 SAM 的差異

- SAM：AWS原生，底層使用CloudFormation。
- Serverless Framework：第三方工具，以雲端抽象設定為主。
- SAM偏向無伺服器AWS資源。
- Serverless Framework插件生態較廣，可整合多種部署、日誌及測試工具。

本專案初期選擇其一即可，會混用兩種工具會增加維運複雜度。

## 3. 建議專案結構

```text
pingpong-service/
├── serverless.yml
├── src/
│   └── app.py
├── tests/
├── requirements.txt
└── README.md
```

## 4. 基本設定範例

```yaml
service: pingpong-service

provider:
  name: aws
  runtime: python3.12
  region: ap-northeast-1
  environment:
    TABLE_NAME: PingRequestCounts

functions:
  ping:
    handler: src/app.lambda_handler
    events:
      - httpApi:
          path: /ping
          method: get

resources:
  Resources:
    PingTable:
      Type: AWS::DynamoDB::Table
      Properties:
        TableName: PingRequestCounts
        BillingMode: PAY_PER_REQUEST
        AttributeDefinitions:
          - AttributeName: ipAddress
            AttributeType: S
          - AttributeName: hourBucket
            AttributeType: S
        KeySchema:
          - AttributeName: ipAddress
            KeyType: HASH
          - AttributeName: hourBucket
            KeyType: RANGE
```

實際設定可能因版本而異，部署前應先確認框架與插件版本。

## 5. 常用命令

```bash
serverless deploy
serverless deploy function -f ping
serverless invoke -f ping
serverless invoke local -f ping
serverless info
serverless remove
serverless logs -f ping
```

安裝前需要 Node.js 與 npm。

## 6. 部署流程

1. 安裝 Serverless CLI。
2. 設定 AWS CLI profile 或環境變數。
3. 撰寫 `serverless.yml`。
4. 執行 `serverless deploy`。
5. 從輸出取得 API 端點。
6. 使用 log與metrics觀察執行狀況。

## 7. Python依賴管理

Serverless Framework不一定會自動安裝 Python套件。常見做法：

- 使用 `serverless-python-requirements`插件
- 建立 `requirements.txt`
- 本地測試安裝相同套件

但本專案若只使用AWS SDK，可注意 boto3 在Lambda執行環境可能已提供，部署設定仍可依團隊規範列入依賴。

## 8. 權限設定

可在 provider中設定 iam role statements：

```yaml
provider:
  iam:
    role:
      statements:
        - Effect: Allow
          Action:
            - dynamodb:UpdateItem
          Resource:
            - arn:aws:dynamodb:ap-northeast-1:123456789012:table/PingRequestCounts
```

正式環境建議限制到明確table ARN及必要動作。

## 9. stages 與環境

可透過stage區分不同環境：

```bash
serverless deploy --stage dev
serverless deploy --stage prod
```

可搭配不同資料表名稱、記憾體、Region及IAM帳戶。

## 10. 適用場景

適合：

- 已使用Node.js工具鏈或Serverless plugin生態
- 希望以單一設定檔管理AWS無伺服器資源
- 部署CLI操作習慣成熟的團隊

本專案若首次接觸無伺服器工具，AWS SAM通常更直觀。
