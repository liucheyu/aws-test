# boto3 使用手冊

## 1. boto3 是什麼

boto3 是 AWS 官方提供的 Python SDK，可讓Python程式操作AWS服務，包括：

- DynamoDB
- Lambda
- S3
- API Gateway管理操作
- Secrets Manager
- CloudWatch

boto3不是部署工具。它讓程式在執行時呼叫AWS API；部署工具如SAM、Terraform或Serverless Framework負責建立資源。

## 2. 安裝

本地開發：

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install boto3
```

確認安裝：

```python
import boto3
print(boto3.__version__)
```

AWS Lambda使用Python runtime時，boto3可能已在執行環境內建，但不同runtime版本可能提供不同版本；正式專案可依部署策略鎖定依賴。

## 3. 認證方式

不建議在程式中寫入：

```python
AWS_ACCESS_KEY_ID = "..."
AWS_SECRET_ACCESS_KEY = "..."
```

較安全的方式：

- 本地：AWS CLI設定的profile
- Lambda：執行角色（Execution Role）
- EC2或容器：Instance/Task Role
- CI/CD：短期OIDC憑證

基本profile設定：

```bash
aws configure
aws configure list
```

## 4. 建立DynamoDB Client或Resource

Client：較接近AWS API：

```python
import boto3

dynamodb = boto3.client("dynamodb", region_name="ap-northeast-1")
```

Resource：提供較高階物件介面：

```python
import boto3

dynamodb = boto3.resource("dynamodb", region_name="ap-northeast-1")
table = dynamodb.Table("PingRequestCounts")
```

初學者一般先使用Resource，已熟悉低階API再使用Client。

## 5. 原子增加計數

```python
import os
import boto3

TABLE_NAME = os.environ["TABLE_NAME"]
dynamodb = boto3.resource("dynamodb")
table = dynamodb.Table(TABLE_NAME)


def increment(ip_address: str, hour_bucket: str, expires_at: int) -> int:
    response = table.update_item(
        Key={
            "ipAddress": ip_address,
            "hourBucket": hour_bucket,
        },
        UpdateExpression="SET expiresAt = if_not_exists(expiresAt, :ttl) ADD #count :one",
        ExpressionAttributeNames={
            "#count": "count",
        },
        ExpressionAttributeValues={
            ":ttl": expires_at,
            ":one": 1,
        },
        ReturnValues="UPDATED_NEW",
    )

    return int(response["Attributes"]["count"])
```

這種作法可讓同一筆資料的併發更新以DynamoDB原子操作處理。

## 6. 取得資料

```python
response = table.get_item(
    Key={
        "ipAddress": "203.0.113.10",
        "hourBucket": "2026-12-12T12",
    }
)

item = response.get("Item")
```

若需要查詢多筆資料但未建立正確key模型，容易使用低效的 `scan()`。應優先設計符合查詢需求的Primary Key或必要Index。

## 7. 錯誤處理

常見例外：

- `ClientError`
- `NoCredentialsError`
- `EndpointConnectionError`
- `ParamValidationError`
- `ResourceNotFoundException`
- `ProvisionedThroughputExceededException`

範例：

```python
from botocore.exceptions import ClientError

try:
    response = table.update_item(...)
except ClientError as error:
    code = error.response["Error"]["Code"]
    print(f"DynamoDB error: {code}")
    raise
```

生產環境不應將完整AWS回應或憑證記錄到日誌。

## 8. Lambda中的設定建議

將client建立在handler外：

```python
import boto3

dynamodb = boto3.resource("dynamodb")
```

這樣同一暖執行環境可重用client，減少重複建立的成本。不應在handler內每次建立所有資源。

環境變數保存資料表名稱：

```python
import os

TABLE_NAME = os.environ["TABLE_NAME"]
```

## 9. 本地模擬

可選方式：

- DynamoDB Local
- LocalStack
- AWS實際DynamoDB資料表搭配測試帳戶或profile
- 單元測試使用moto等mock套件

本地模擬可加快開發，但正式部署前仍應在AWS環境驗證IAM與區域設定。

## 10. 常見問題

- **NoCredentialsError**：沒有可用的AWS認證。
- **AccessDeniedException**：IAM權限不足。
- **TableNotFound**：資料表名稱、Region或帳戶錯誤。
- **ValidationException**：Key或參數格式不符。
- **Decimal問題**：低階DynamoDB client使用數值需注意Decimal型別。
- **冷啟動較慢**：匯入過多套件或建立無必要的AWS client。
