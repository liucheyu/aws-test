# Terraform 使用手冊

## 1. Terraform 是什麼

Terraform 是 HashiCorp提供的 Infrastructure as Code（IaC）工具，可以宣告式設定檔管理 AWS、Azure、GCP及第三方服務資源。

Terraform不是專為Lambda設計；它是一套通用雲端資源管理工具。

## 2. 核心概念

- **Provider**：對應雲端平台，例如 AWS provider。
- **Resource**：建立的雲端資源，例如 Lambda或DynamoDB。
- **Data Source**：讀取既有資源資料。
- **Variable**：可變輸入，例如 Region 或資料表名稱。
- **Output**：部署後輸出的資訊，例如 API URL。
- **State**：記錄已部署資源與設定的狀態。
- **Module**：可重用的Terraform資源集合。

## 3. 建議目錄結構

```text
terraform/
├── main.tf
├── variables.tf
├── outputs.tf
├── terraform.tfvars
└── versions.tf
```

或以環境拆分：

```text
terraform/
├── modules/
└── environments/
    ├── dev/
    └── prod/
```

## 4. AWS Provider範例

```hcl
terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = var.aws_region
}
```

不要將AWS access key寫入 `.tf`檔案。應使用AWS CLI profile、環境變數或工作負載角色。

## 5. DynamoDB資源範例

```hcl
resource "aws_dynamodb_table" "ping_requests" {
  name         = "PingRequestCounts"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "ipAddress"
  range_key    = "hourBucket"

  attribute {
    name = "ipAddress"
    type = "S"
  }

  attribute {
    name = "hourBucket"
    type = "S"
  }

  ttl {
    attribute_name = "expiresAt"
    enabled        = true
  }
}
```

## 6. Lambda部署需注意

Terraform需要定義：

- Lambda zip 套件或 container image
- IAM Role與Policy
- Runtime、Handler、Timeout與環境變數
- Lambda與API Gateway權限
- API Gateway route與integration

以zip部署時，通常先在建置階段產生包含程式與依賴的壓縮檔，再由Terraform參考其路徑。

## 7. 常用流程

```bash
terraform fmt
terraform validate
terraform init
terraform plan
terraform apply
terraform destroy
```

- `init`：初始化Provider與backend。
- `plan`：預覽變更，不會直接套用。
- `apply`：建立或修改資源。
- `destroy`：刪除托管資源。

## 8. State管理

State記錄資源實際設定，應妥善保護。

團隊專案建議使用：

- S3保存state
- DynamoDB state locking
- 加密與最小存取權限
- 不要將state提交到Git

若使用同一份state而無locking，可能兩人同時部署並互相覆蓋資源。

## 9. 環境切換

可使用：

- Terraform workspace
- 不同目錄與backend
- 同一module搭配不同tfvars

對正式專案，建議分開dev與prod帳戶或明確區分資源名稱。

## 10. 適用場景

適合：

- 大型多雲或跨服務基礎建設
- 已由Terraform管理整體AWS環境
- 需要嚴格審核、state和CI/CD
- 同時管理Lambda以外的大量資源

若專案僅是初期AWS無伺服器服務，SAM較簡單；若已有Terraform平台，則應沿用Terraform。
