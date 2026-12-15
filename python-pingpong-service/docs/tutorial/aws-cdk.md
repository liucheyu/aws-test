# AWS CDK 使用手冊

## 1. 名稱釐清

AWS基礎設施設定工具常見名稱有：

- **AWS CDK**：AWS Cloud Development Kit，以程式語言建立雲端資源。

本手冊採用 AWS CDK說明。

## 2. AWS CDK 是什麼

AWS CDK允許使用Python、TypeScript、Java、C#等語言定義AWS資源，然後合成為CloudFormation模板再部署。

流程：

```text
Python/CDK程式 -> synthesize -> CloudFormation模板 -> 部署AWS資源
```

## 3. 與SAM、Terraform的差異

- SAM：專注無伺服器，語法是YAML或簡化CloudFormation。
- Terraform：通用多雲IaC工具，使用HCL。
- AWS CDK：以程式語言建立資源，底層仍是CloudFormation。

CDK適合希望共享程式邏輯、型別、函式及測試框架的開發團隊。

## 4. 建議專案結構

```text
cdk/
├── app.py
├── cdk.json
├── requirements.txt
└── stacks/
    └── pingpong_stack.py
```

## 5. 基本Python Stack範例

```python
from aws_cdk import (
    Stack,
    aws_dynamodb as dynamodb,
    aws_lambda as lambda_,
    aws_apigateway as apigateway,
)
from constructs import Construct


class PingPongStack(Stack):
    def __init__(self, scope: Construct, construct_id: str, **kwargs) -> None:
        super().__init__(scope, construct_id, **kwargs)

        table = dynamodb.Table(
            self,
            "PingRequestCounts",
            table_name="PingRequestCounts",
            partition_key=dynamodb.Attribute(
                name="ipAddress",
                type=dynamodb.AttributeType.STRING,
            ),
            sort_key=dynamodb.Attribute(
                name="hourBucket",
                type=dynamodb.AttributeType.STRING,
            ),
            billing_mode=dynamodb.BillingMode.PAY_PER_REQUEST,
        )

        handler = lambda_.Function(
            self,
            "PingFunction",
            runtime=lambda_.Runtime.PYTHON_3_12,
            handler="app.lambda_handler",
            code=lambda_.Code.from_asset("src"),
        )

        table.grant_read_write_data(handler)

        api = apigateway.RestApi(self, "PingApi")
        ping = api.root.add_resource("ping")
        ping.add_method("GET", apigateway.LambdaIntegration(handler))
```

這個範例透過程式建立DynamoDB、Lambda與API Gateway，並給Lambda讀寫資料表的權限。

## 6. 常用命令

```bash
cdk init app --language python
cdk synth
cdk diff
cdk deploy
cdk destroy
```

安裝前需有 Node.js、AWS CLI及相對應的CDK套件。

## 7. Constructs 與L2 Constructs

- **Construct**：可建立單一或一組AWS資源的程式元件。
- **L1 Construct**：接近CloudFormation原始層級。
- **L2 Construct**：提供較安全與便利的預設設定。
- **Pattern**：包含常見架構的高階組合。

初學時優先使用L2 Construct，減少手動設定細節。

## 8. 權限管理

CDK常提供grant方法，例如：

```python
table.grant_read_write_data(handler)
```

它會自動產生對應IAM權限。正式環境仍應檢查合成後的CloudFormation或IAM policy，確認沒有授予過大權限。

## 9. 測試與合成

可使用：

- Python單元測試檢查CDK建立的資源
- `cdk diff`確認部署變更
- `cdk synth`檢查產生的CloudFormation模板
- snapshot或assertion測試避免設定意外變動

## 10. 適用場景

適合：

- 開發者熟悉Python或TypeScript
- 希望以程式重複建立架構元件
- 已使用AWS原生服務
- 需要單元測試及型別檢查

若團隊更習慣簡單YAML或HCL，SAM或Terraform可能更容易維護。
