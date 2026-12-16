# 開發環境配置

本教學準備 Go HTTP API、WebSocket 回音程式及 Node.js WebSocket 用戶端的開發環境。本地資料庫使用 Docker 執行 DynamoDB Local；Go server 提供 HTTP `GET /ping` 與 WebSocket `/ws`。

適用於 Windows、macOS 和 Linux。Windows 範例使用 PowerShell；macOS 和 Linux 範例使用 bash 或 zsh。除非另有註明，指令在終端機執行。安裝軟體後若指令找不到，先重新開啟終端機或 VS Code。

## 1. 安裝 Go

1. 到 [Go 下載頁面](https://go.dev/dl/)選擇符合作業系統和 CPU 架構的穩定版本。
2. 依照 [Go 官方安裝指南](https://go.dev/doc/install)安裝。Linux 使用壓縮檔安裝時，記得依指南將 Go 的 `bin` 目錄加入 `PATH`；Windows 和 macOS 的安裝程式通常會設定好。
3. 重新開啟終端機，確認版本：

   ```sh
   go version
   go env GOPATH
   ```

`GOPATH` 是 Go 存放模組快取及部分工具的位置，不需要把本專案放在 `GOPATH` 裡。若安裝的 Go 命令列工具無法執行，確認 `go env GOBIN` 指定的目錄是否在 `PATH`；若 `GOBIN` 為空，預設是 `GOPATH` 下的 `bin` 目錄。

## 2. 安裝及設定 VS Code

1. 依照 [VS Code 安裝指南](https://code.visualstudio.com/docs/setup/setup-overview)安裝 VS Code。
2. 選擇 **File > Open Folder**，開啟本專案目錄。
3. 在擴充功能搜尋並安裝 [Go](https://marketplace.visualstudio.com/items?itemName=golang.go)（識別碼 `golang.go`）。
4. 開啟一個 Go 檔案，依提示安裝工具；也可以從命令面板執行 **Go: Install/Update Tools**，選擇所需工具。`gopls` 提供補完、導覽及診斷；Delve 提供偵錯功能。安裝工具需要網路。
5. 命令面板可用 Windows/Linux 的 `Ctrl+Shift+P` 或 macOS 的 `Cmd+Shift+P` 開啟；終端機可由 **Terminal > New Terminal** 開啟。

可在命令面板選擇 **Preferences: Open Workspace Settings (JSON)**，將以下設定加入工作區設定的 JSON 物件中：

```json
"[go]": {
    "editor.defaultFormatter": "golang.go",
    "editor.formatOnSave": true
}
```

若已有 `[go]` 設定，請合併其中的欄位，而不是新增重複的鍵。儲存 Go 檔案時會自動格式化；也可執行 **Format Document**。設定與功能詳見 [Go in VS Code](https://code.visualstudio.com/docs/languages/go)。

## 3. 安裝 Node.js

Go 伺服器提供 `/ws` WebSocket endpoint。Node.js 可用來連線測試；使用 Node.js 22.4 以上版本時，可用內建的 `WebSocket` API，不必安裝 npm WebSocket 套件。

1. 從 [Node.js 下載頁面](https://nodejs.org/en/download)安裝適合目前作業系統的 LTS 版本。npm 通常隨 Node.js 一同安裝。
2. 重新開啟終端機，確認版本：

   ```sh
   node --version
   npm --version
   ```

目前不需要執行 `npm init` 或安裝套件。若選用不支援內建 `WebSocket` API 的 Node.js 版本或改用其他用戶端函式庫，再依實際需要安裝 npm 依賴並保留 `package-lock.json`。

## 4. 安裝 Docker

DynamoDB Local 會在本機容器中執行，不需要另外在主機安裝 Java。

1. Windows 和 macOS 可安裝 [Docker Desktop](https://docs.docker.com/desktop/)；Linux 可依系統選擇 Docker Desktop 或 [Docker Engine](https://docs.docker.com/engine/install/)。
2. 啟動 Docker Desktop 或 Docker Engine，並確認目前使用者有權限連線到 Docker daemon。
3. 確認客戶端及 daemon：

   ```sh
   docker --version
   docker info
   ```

若 `docker info` 失敗，先確認 Docker 已啟動；Windows 使用 Docker Desktop 時，也請依安裝提示完成 WSL 2 等必要設定。

## 5. 啟動 DynamoDB Local

以下指令使用 AWS 的官方映像，將容器的 8000 port 限定發布到本機 `127.0.0.1:8000`，避免直接對外開放。首次執行會下載映像；若已有同名容器或 port 已被占用，請先確認現有服務，勿直接刪除別人的容器。

```sh
docker run -d --name go-pingpong-dynamodb -p 127.0.0.1:8000:8000 amazon/dynamodb-local:latest -jar DynamoDBLocal.jar -sharedDb -disableTelemetry
```

`-sharedDb` 讓連線共用同一個本地資料庫。這個簡單配置將資料保留在容器內：停止再啟動同一容器時資料仍在，但**刪除容器時資料也會消失**。若之後需要在重建容器後保留資料，應另外設定持久化儲存。`latest` 會隨官方版本更新；需要可重現環境時，應改用團隊確認過的固定映像版本。

確認容器狀態及查看日誌：

```sh
docker ps --filter name=go-pingpong-dynamodb
docker logs go-pingpong-dynamodb
```

後續可停止及重新啟動同一個容器：

```sh
docker stop go-pingpong-dynamodb
docker start go-pingpong-dynamodb
```

若 8000 port 被占用，可在首次建立容器時改用例如 `-p 127.0.0.1:8001:8000`，並將下方及後續程式的本機 endpoint 改為 `http://localhost:8001`。不要對已建立的容器再次執行 `docker run`；應使用 `docker start`。

### 驗證 DynamoDB Local

安裝 [AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html) 後，可用以下方式確認服務能處理請求。請開啟**專用的新終端機**執行：這些環境變數只供本地測試，不要用來連線正式 AWS。關閉該終端機即可結束這些設定，不會修改既有 AWS 設定檔。

Windows PowerShell：

```powershell
$env:AWS_ACCESS_KEY_ID = "local"
$env:AWS_SECRET_ACCESS_KEY = "local"
$env:AWS_SESSION_TOKEN = ""
aws dynamodb list-tables --endpoint-url http://localhost:8000 --region ap-northeast-3
```

macOS / Linux：

```sh
AWS_ACCESS_KEY_ID=local AWS_SECRET_ACCESS_KEY=local AWS_SESSION_TOKEN= aws dynamodb list-tables --endpoint-url http://localhost:8000 --region ap-northeast-3
```

成功時會看到 `TableNames` 清單；新資料庫通常是空清單。測試用的憑證不必是真實 AWS 金鑰，但 CLI 和 SDK 仍需要憑證及區域。每次使用 CLI 時都要指定本地 `--endpoint-url`；省略它可能轉而連線 AWS。後續 Go 程式也需要明確設定本地 endpoint。

如果無法連線，先檢查 `docker ps` 和 `docker logs go-pingpong-dynamodb`，再確認 port 及 endpoint 一致。DynamoDB Local 與雲端服務並非完全相同，差異請參考 [AWS 使用說明](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DynamoDBLocal.UsageNotes.html)。

建立table

Windows PowerShell：
```
$env:AWS_ACCESS_KEY_ID = "local"
$env:AWS_SECRET_ACCESS_KEY = "local"
$env:AWS_SESSION_TOKEN = ""

aws dynamodb create-table --table-name PingCounts --attribute-definitions AttributeName=hour,AttributeType=S --key-schema AttributeName=hour,KeyType=HASH --billing-mode PAY_PER_REQUEST --endpoint-url http://localhost:8000 --region ap-northeast-3
```

macOS / Linux：
```
AWS_ACCESS_KEY_ID=local AWS_SECRET_ACCESS_KEY=local AWS_SESSION_TOKEN= aws dynamodb list-tables --endpoint-url http://localhost:8000 --region ap-northeast-3
AWS_ACCESS_KEY_ID=local AWS_SECRET_ACCESS_KEY=local AWS_SESSION_TOKEN= aws dynamodb create-table --table-name PingCounts --attribute-definitions AttributeName=hour,AttributeType=S --key-schema AttributeName=hour,KeyType=HASH --billing-mode PAY_PER_REQUEST --endpoint-url http://localhost:8000 --region ap-northeast-3
```

## 6. Go module 與依賴

Go module 是一組相關 Go package 與其依賴的管理單位。專案根目錄的 `go.mod` 記錄 module 路徑、Go 版本需求及依賴；使用外部依賴後通常也會產生記錄校驗值的 `go.sum`。兩者都應納入版本控制。

在**尚未有 `go.mod`** 的專案根目錄，可使用以下指令初始化一次：

```sh
go mod init example.com/go-tutorial
```

這個路徑只是本地練習用範例，請在建立前換成專案實際決定的 module 路徑；若將來要供其他專案下載，應使用對應的儲存庫路徑。已有 `go.mod` 時不需再次初始化；若修改 module 路徑，也要同步修改專案內的 import 路徑。

### 本專案會用到的依賴

目前 `go.mod` 使用 AWS SDK for Go v2 存取 DynamoDB，以及 Gorilla WebSocket 升級 HTTP 連線。HTTP 路由與 JSON 處理使用 Go 標準函式庫。Node.js WebSocket 用戶端使用 Node.js 22.4 以上版本的內建 API，不需 npm 依賴。

| 用途 | 依賴 | 說明 |
| --- | --- | --- |
| HTTP REST API | 無 | 使用標準函式庫 `net/http`、`encoding/json` 即可。 |
| Go WebSocket 伺服器 | `github.com/gorilla/websocket` | 用於將 HTTP 連線升級為 WebSocket。 |
| DynamoDB 存取 | `github.com/aws/aws-sdk-go-v2/config`、`github.com/aws/aws-sdk-go-v2/service/dynamodb` | AWS SDK for Go v2 的設定載入與 DynamoDB 用戶端；本地 DynamoDB Local 也透過此 SDK 存取。 |
| DynamoDB struct 編解碼（可選） | `github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue` | 需要將 Go struct 與 DynamoDB attribute map 互相轉換時才加入。 |
| Node.js WebSocket 用戶端 | 無（Node.js 22.4 以上） | 使用 Node.js 內建 `WebSocket` API；不需要 npm 套件。 |

DynamoDB Local 由 Docker 容器提供，不是 Go module。AWS CLI 是用來手動驗證本地 DynamoDB 的獨立工具，也不是應用程式依賴。第三方模組應在程式實際使用時加入，不必預先安裝未使用的依賴。

### 引入 Go 依賴

在專案根目錄（包含 `go.mod` 的目錄）執行 `go get`，並只加入即將由程式碼使用的套件。例如開始實作 WebSocket 伺服器及 DynamoDB 存取時：

```sh
go get github.com/gorilla/websocket
go get github.com/aws/aws-sdk-go-v2/config
go get github.com/aws/aws-sdk-go-v2/service/dynamodb
```

若程式需要透過 struct 轉換 DynamoDB 資料，再另外加入：

```sh
go get github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue
```

套件加入後，在 Go 程式中匯入並使用它們，再執行 `go mod tidy` 整理 `go.mod` 和 `go.sum`。`go get` 會解析並記錄相容的模組版本及其必要依賴；`go mod tidy` 會依程式實際使用的匯入整理依賴，因此尚未被程式碼使用的套件可能會被移除。請將更新後的 `go.mod` 與 `go.sum` 一併納入版本控制。不要為標準函式庫執行 `go get`。

### Go module 常用指令

```sh
go mod tidy
go list -m all
```

`go mod tidy` 會依程式中的 import 新增或移除依賴並更新 `go.mod`、`go.sum`，可能需要網路；`go list -m all` 顯示目前的模組依賴。標準函式庫（例如 `net/http`）不需要另外安裝；第三方套件應在實際實作時依需要加入，不必先預裝。

## 7. 驗證 Go 執行與建置

本專案已有 HTTP API 範例，程式入口位於 `cmd/pingpong/main.go`。若要在不改動專案程式碼與 module 的情況下驗證 Go 環境，請自行選擇一個**獨立的空練習目錄**並在終端機進入該目錄，再執行：

```sh
go mod init example.com/go-env-check
```

在練習目錄建立 `main.go`：

```go
package main

import "fmt"

func main() {
	fmt.Println("Go environment is ready")
}
```

在同一目錄執行：

```sh
go run .
go test ./...
go vet ./...
```

`go run .` 會編譯並執行，應輸出 `Go environment is ready`；`go test ./...` 執行目前 module 下各 package 的測試，沒有測試時會顯示 `[no test files]`；`go vet ./...` 檢查常見的可疑程式碼。

建立並執行獨立的執行檔：

Windows PowerShell：

```powershell
go build -o env-check.exe .
.\env-check.exe
```

macOS / Linux：

```sh
go build -o env-check .
./env-check
```

兩者都應輸出 `Go environment is ready`。`go run` 適合開發時快速執行；`go build` 會留下執行檔。以上指令都在獨立練習目錄執行；建置本專案的 HTTP API，請依第 8 節於專案根目錄執行 `go run ./cmd/pingpong`。

## 8. HTTP REST API：GET /ping

`cmd/pingpong/main.go` 負責建立 DynamoDB 用戶端及 HTTP server；`internal/httpapi` 負責註冊路由及處理 HTTP 請求，`internal/pingcounter` 封裝 DynamoDB 計數。這樣各 package 可分別測試，不需要啟動正式 server 才能測試 handler。

目前 Go 程式的目錄大致如下：

```text
cmd/pingpong/main.go
internal/httpapi/
  api.go
  ping_handler.go
  websocket_handler.go
  api_test.go
internal/pingcounter/
  dynamodb.go
  dynamodb_test.go
go.mod
```

`cmd/` 放可執行程式入口；`internal/` 放只供本 module 使用的 package。不同目錄代表不同 Go package，跨 package 使用時要 import，並以大寫開頭的識別字匯出需要使用的名稱。

### 建立本地計數資料表

`/ping` 每次收到 GET 請求，或 `/ws` 每次收到文字訊息，都會將 DynamoDB 中「目前 UTC 小時」的計數原子遞增 1。資料表使用 `hour`（String）作為 partition key，`count`（Number）儲存計數。首次使用時，請在第 5 節設定好本地測試憑證的同一個專用終端機，先確認資料表不存在，再建立：

```sh
aws dynamodb list-tables --endpoint-url http://localhost:8000 --region ap-northeast-3
aws dynamodb create-table --table-name PingCounts --attribute-definitions AttributeName=hour,AttributeType=S --key-schema AttributeName=hour,KeyType=HASH --billing-mode PAY_PER_REQUEST --endpoint-url http://localhost:8000 --region ap-northeast-3
```

資料表已存在時不要再次建立。未指定模式時，程式使用本地 endpoint `http://localhost:8000`、region `ap-northeast-3` 及僅供 DynamoDB Local 使用的 `local` 測試憑證；不要將這組憑證用於 AWS 雲端服務。

### 切換 DynamoDB 環境

以下環境變數供 Go 程式使用：

| 變數 | 說明 |
| --- | --- |
| `ENV_MODE` | `local`（預設）或 `aws`；其他值會使程式啟動失敗。 |
| `DYNAMODB_ENDPOINT` | 僅限 `local` 模式，自訂 HTTP(S) endpoint；未指定時為 `http://localhost:8000`。 |
| `DYNAMODB_TABLE_NAME` | 資料表名稱，未指定時為 `PingCounts`。 |
| `AWS_REGION` | `aws` 模式的 region；也可使用 SDK 支援的其他 region 設定。`local` 模式固定使用 `ap-northeast-3`。 |

`aws` 模式使用 AWS SDK 預設憑證鏈，不使用本機測試憑證；在 EC2 使用 instance role，在 ECS Fargate 使用 task role。本機連 AWS 時可以使用已設定的 AWS profile，例如在 PowerShell：

```powershell
$env:ENV_MODE = "aws"
$env:AWS_REGION = "ap-northeast-3"
$env:AWS_PROFILE = "my-dev-profile"
go run .\cmd\pingpong
```

切換前請確認 AWS 帳號、region、表名及憑證；環境變數中的 AWS 憑證可能優先於 profile。AWS 資料表必須事先建立，包含 String partition key `hour`；程式使用的角色至少需要該表的 `dynamodb:UpdateItem` 權限。`aws` 模式不接受 `DYNAMODB_ENDPOINT`，並忽略 SDK 設定的 DynamoDB 自訂 endpoint；缺少 region 或配置衝突時會報錯，不會退回本機。兩種模式的資料各自獨立。

若要在同一 PowerShell 終端機切回本機，移除模式及自訂 endpoint 設定，例如 `Remove-Item Env:ENV_MODE, Env:DYNAMODB_ENDPOINT -ErrorAction SilentlyContinue`。`local` 模式使用假憑證，即使環境中另有 AWS 憑證也不會使用。

### 啟動及呼叫 API

在專案根目錄執行：

```sh
go run ./cmd/pingpong
```

Server 僅監聽本機 `127.0.0.1:8081`。保持該終端機執行，另開一個終端機呼叫：

Windows PowerShell：

```powershell
Invoke-RestMethod -Method Get -Uri http://localhost:8081/ping
```

macOS / Linux：

```sh
curl http://localhost:8081/ping
```

成功時回傳 JSON，`timestamp` 是請求時間（UTC），`countPerHour` 是該 UTC 小時累積的請求數；該小時第一次呼叫 `/ping` 或 `/ws` 才會是 `1`：

```json
{
  "status": "ok",
  "message": null,
  "timestamp": "2026-12-14T08:00:00Z",
  "countPerHour": 1
}
```

每次 GET 都會更新計數；其他 HTTP method 回傳 `405 Method Not Allowed`，其他路徑回傳 `404 Not Found`。若 DynamoDB 無法連線或更新失敗，API 回傳 `500 Internal Server Error`，詳細原因會記錄在執行 server 的終端機。

## 9. WebSocket 回音

Go server 在 `ws://localhost:8081/ws` 接受 WebSocket 連線。每收到一個文字訊息，就把原文放進 JSON 回應的 `message`，並共用 REST API 的每小時計數；連線本身不會增加計數。二進位訊息不支援，超過 1 MiB 的訊息會被拒絕。

先依第 8 節啟動 DynamoDB Local、建立 `PingCounts` 資料表並啟動 Go server，然後在另一個終端機的專案根目錄執行：

```sh
cd client_test
node client.js
```

使用 Node.js 22.4 以上版本，不需要安裝 npm 套件。連線成功後輸入文字並按 Enter 送出，包含空白行也會送出；程式會持續顯示伺服器回應，按 Ctrl+C 或結束輸入可關閉連線。訊息上限為 UTF-8 編碼後 1 MiB，超過時不會送出。連線失敗或伺服器斷線時會顯示訊息，不會自動重連。

執行用戶端自動測試（不需要啟動伺服器）：

```sh
node --test client.test.js
```

成功時會印出類似以下 JSON；`timestamp` 和計數會依執行時間而變動：

```json
{"status":"ok","message":"hello","timestamp":"2026-12-14T08:00:00Z","countPerHour":2}
```

可在多個終端機同時執行用戶端指令測試多個連線。每個 WebSocket 連線都由獨立的 HTTP handler 持續讀取訊息；DynamoDB 的原子遞增可共同維護每小時計數。

## 10. 常見問題與參考資料

* **找不到 `go`、`node` 或 `docker`**：確認已安裝、終端機已重新開啟，並檢查系統 `PATH`。
* **VS Code 無法補完或偵錯**：確認已安裝 Go 擴充功能及其提示的工具，並以資料夾方式開啟包含 `go.mod` 的專案；必要時查看 VS Code 的 Output 面板中 Go 相關訊息。
* **`go mod init` 提示已有 `go.mod`**：確認目前所在目錄；現有 module 不需重複初始化。
* **Docker 容器無法啟動**：檢查 daemon 狀態、容器名稱與 port 是否衝突，再查看容器日誌。
* **DynamoDB 連線失敗**：確認容器正在執行、endpoint 和發布的 port 正確，以及 CLI 有測試用憑證與 region。

官方文件：[Go 文件](https://go.dev/doc/)、[Go modules](https://go.dev/doc/modules/)、[VS Code Go](https://code.visualstudio.com/docs/languages/go)、[Node.js](https://nodejs.org/en/docs)、[Docker](https://docs.docker.com/)、[DynamoDB Local](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DynamoDBLocal.DownloadingAndRunning.html)。

## 11. 部署至 AWS EC2 與 ECS Fargate

這一節使用同一份程式及 AWS DynamoDB，分別練習：

1. **EC2**：自己管理 Linux 虛擬機、程式與 Nginx。
2. **ECS Fargate**：將 Go 程式和 Nginx 分別打包成容器，交由 ECS service 執行。

兩種方式可擇一操作；使用前都需要先完成「共用準備」。本節以 **Windows PowerShell** 作為開發電腦終端機，EC2 上的指令則使用 **Amazon Linux 2023 的 shell**。AWS 主控台介面可能隨時間調整，欄位名稱請以主控台為準。

### 11.1 部署前先了解

* **目前的限制**：Go server 固定監聽 `127.0.0.1:8081`，只有同一台主機或同一個 ECS task 內能連到它。單純開啟 security group 的 8081 port 並不能讓外部連入。本節不修改 Go 程式，而是讓 Nginx 監聽 `8080` 並轉送至 `127.0.0.1:8081`；Nginx 同時支援 HTTP 及 WebSocket 升級。
* **網路路徑**：EC2 是 `client → EC2:8080 → Nginx → Go:8081 → DynamoDB`；Fargate 是 `client → task:8080 → Nginx 容器 → Go 容器:8081 → DynamoDB`。Fargate 同一 task 的容器共用網路，可透過 `localhost` 互通。
* **費用**：EC2、EBS、公用 IPv4、Fargate、ECR、CloudWatch Logs、DynamoDB 等可能產生費用，測試前先查看各服務的定價及帳號額度。不要假設免費方案涵蓋全部資源。
* **安全性**：以下以公網 HTTP／`ws://` 且僅允許自己的固定公網 IP 存取，方便短時間測試；本程式沒有使用者驗證，傳輸也未加密，**不適合正式或敏感資料**。若無法限制來源 IP，請勿直接公開此測試服務。
* 範例使用 `ap-northeast-3`、`PingCounts`、Linux **x86_64/amd64**。region、帳號及資源名稱都可以修改，但同一次部署必須一致。本節不會自動建立或清除資源。

### 11.2 共用準備：AWS 帳號、DynamoDB 與 IAM

#### 確認帳號和 region

1. 準備有權限建立或管理 EC2、ECS、ECR、IAM、DynamoDB、VPC security group 及 CloudWatch Logs 的 AWS 帳號；建立資源的人還需有權將對應 role 傳給 EC2／ECS（`iam:PassRole`）。實際所需權限依選擇的部署方式而異。
2. 在開發電腦安裝 AWS CLI v2，並使用組織提供的登入方式設定 profile；若使用 IAM Identity Center，先執行 `aws sso login --profile my-dev-profile`。**不要使用第 5 節 DynamoDB Local 的假憑證終端機操作 AWS**。
3. 開啟新的 PowerShell；將 profile 換成自己的，再確認輸出的 `Account` 是預期的帳號：

   ```powershell
   $env:AWS_PROFILE = "my-dev-profile"
   $env:AWS_REGION = "ap-northeast-3"
   aws sts get-caller-identity
   ```

若終端機已有 `AWS_ACCESS_KEY_ID` 等憑證環境變數，可能覆蓋 profile；不要在這裡設定本機測試用的 `local` 憑證。下文 `<ACCOUNT_ID>`、`<REGION>`、`<MY_PUBLIC_IP>` 等佔位符都要替換，不包含尖括號。

#### 建立雲端資料表

在 DynamoDB 主控台選擇相同 region，確認是否已有 `PingCounts`；若沒有，建立：

| 欄位 | 值 |
| --- | --- |
| Table name | `PingCounts` |
| Partition key | `hour`，型別 `String` |
| Sort key | 不設定 |
| Capacity mode | On-demand（測試用，依實際用量計費） |

等資料表狀態為 **Active**。不要使用 DynamoDB Local 的 `--endpoint-url`；雲端資料表和本機資料互不相通。若已有同名表，先確認其帳號、region、用途和 key 結構，不要刪除或覆寫別人的資料。

#### 建立應用程式的 DynamoDB 權限

在 IAM 主控台建立 customer managed policy，例如 `PingPongDynamoDBUpdate`。選擇 JSON，替換下列 region、帳號與表名後儲存：

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "dynamodb:UpdateItem",
      "Resource": "arn:aws:dynamodb:<REGION>:<ACCOUNT_ID>:table/PingCounts"
    }
  ]
}
```

此 policy 只給應用程式更新一張表的權限，不包含建立資料表權限。接著依要測試的平台建立角色：

* **EC2**：IAM → Roles → Create role → AWS service → EC2，附加上述 policy，例如命名 `PingPongEC2Role`。透過主控台建立 EC2 role 時，AWS 也會建立對應的 instance profile。
* **Fargate**：IAM → Roles → Create role → AWS service → Elastic Container Service → Elastic Container Service Task，附加上述 policy，例如命名 `PingPongTaskRole`。這是**應用程式的 task role**。
* Fargate 另外需要 **task execution role** 供 ECS 拉取 ECR 映像及傳送 CloudWatch Logs；若沒有現成角色，使用相同的 ECS Task trusted entity 建立 `ecsTaskExecutionRole`，附加 AWS managed policy `AmazonECSTaskExecutionRolePolicy`。它與應用程式的 task role 不同。

程式以 SDK 預設憑證鏈取得角色的臨時憑證；不要把自己的 access key 放入程式、映像或 task definition。角色之外仍需網路能到達 DynamoDB；SCP、建立資源和推送映像使用的是**開發者身分**，不是應用程式角色。

#### 建置 Linux 執行檔

在開發電腦的專案根目錄執行，Go 版本須符合 `go.mod`，並準備好 Go module 依賴：

```powershell
$env:GOOS = "linux"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go build -o pingpong-linux-amd64 .\cmd\pingpong

Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

確認 build 成功且檔案存在後才繼續。這是 Linux 執行檔，不能在 Windows 直接執行；EC2 AMI 和 Fargate task 也要選 x86_64。若使用 ARM64，需同時調整 `GOARCH`、映像平台和 AWS 執行環境。完成交叉編譯後可關閉此 PowerShell，或移除 `GOOS`、`GOARCH`、`CGO_ENABLED`，以免影響後續本機 Go 指令。

### 11.3 EC2：Linux 主機部署

#### 建立 EC2 與 security group

1. 在 EC2 主控台確認 region，選擇 **Launch instance**。選 Amazon Linux 2023、x86_64 AMI 和適合預算的 instance type；建立或選擇 SSH key pair，安全保存私鑰。
2. 選擇具有連往 Internet Gateway 路由的 public subnet，啟用自動指派 public IPv4。這個教學假設 instance 可透過網際網路連 AWS DynamoDB；若使用私有網路，需另外提供 NAT 或正確設定的 VPC endpoint。
3. 建立專用 security group，入站規則僅開放 TCP `22` 和 `8080`，來源都設為自己的公網 IP `/32`（主控台可選 **My IP**）；保留允許外連的規則。不要開放 8081。建立前確認自己的來源 IP，網路變更時可能需要更新規則。
4. 在 Advanced details 的 IAM instance profile 選 `PingPongEC2Role`；啟用 IMDSv2。建立後等待 instance 狀態和 status checks 正常，記下 public IPv4。停止再啟動後 IP 可能改變。

以下的 `<KEY_PATH>` 是本機私鑰路徑。PowerShell 在專案根目錄執行，Windows OpenSSH 可用 `ssh`／`scp`；請依 EC2 主控台 Connect 說明確認私鑰權限：

```powershell
scp -i "<KEY_PATH>" .\pingpong-linux-amd64 ec2-user@<EC2_PUBLIC_IP>:/home/ec2-user/pingpong
ssh -i "<KEY_PATH>" ec2-user@<EC2_PUBLIC_IP>
```

首次 SSH 時應先透過可信方式確認主機指紋。後續此小節的 shell 指令均在 **EC2** 執行。

#### 設定服務與 Nginx

在 EC2 安裝並啟動程式；先將 systemd 設定中的 region 替換為實際 region：

```sh
sudo install -m 755 /home/ec2-user/pingpong /usr/local/bin/pingpong
sudo tee /etc/systemd/system/pingpong.service > /dev/null <<'EOF'
[Unit]
Description=PingPong Go server
After=network-online.target
Wants=network-online.target

[Service]
User=ec2-user
Environment=ENV_MODE=aws
Environment=AWS_REGION=ap-northeast-3
Environment=DYNAMODB_TABLE_NAME=PingCounts
ExecStart=/usr/local/bin/pingpong
Restart=on-failure

[Install]
WantedBy=multi-user.target
EOF
sudo systemctl daemon-reload
sudo systemctl enable --now pingpong
sudo systemctl status pingpong --no-pager
```

如需移除此服務，先停止並取消開機啟動，再刪除 systemd 設定和執行檔：

```sh
sudo systemctl disable --now pingpong
sudo rm /etc/systemd/system/pingpong.service
sudo systemctl daemon-reload
sudo systemctl reset-failed pingpong
sudo rm /usr/local/bin/pingpong
```

這只會移除 EC2 上的服務和執行檔，不會刪除 DynamoDB table 或 IAM role。

服務不需要 `AWS_PROFILE` 或 access key；SDK 使用 EC2 instance role。先在主機內測試，成功時會得到 JSON：

```sh
curl -fsS http://127.0.0.1:8080/ping
sudo journalctl -u pingpong -n 50 --no-pager
```

若回傳 500，先檢查 log 中的 IAM、region、表名和網路錯誤，再繼續。接著安裝 Nginx：

```sh
sudo dnf install -y nginx
```

以下非必要
建立 `/etc/nginx/conf.d/pingpong.conf`，內容如下。若該檔案已存在，請先檢查，不要覆蓋其他服務的設定；`8080` 也必須未被占用。

```nginx
map $http_upgrade $connection_upgrade {
    default upgrade;
    '' close;
}

server {
    listen 8080;
    location / {
        proxy_pass http://127.0.0.1:8081;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $connection_upgrade;
        proxy_read_timeout 3600s;
    }
}
```

在 EC2 執行，檢查設定並啟動：

```sh
sudo nginx -t
sudo systemctl enable --now nginx
sudo systemctl reload nginx
curl -fsS http://127.0.0.1:8080/ping
```

從開發電腦依 11.5 測試 `EC2_PUBLIC_IP:8080`。更新程式時，重新建置並上傳執行檔，替換 `/usr/local/bin/pingpong` 後執行 `sudo systemctl restart pingpong`；重啟會中斷現有 WebSocket 連線。

#### 替代部署方式：S3 + Systems Manager + systemd

這個方式將 Linux 執行檔上傳到 S3，再用 AWS Systems Manager（SSM）Run Command 指示 EC2 下載並安裝，最後交給 systemd 啟動服務。SSM 不會因為 S3 有新檔案就自動部署；每次更新仍要執行 Run Command，或另外建立自動化流程。SSM 本身不需要開放 SSH 入站，但應用程式的連線仍需要自己的網路設定。

**事前準備**

1. 完成 11.2 的 DynamoDB 表與 EC2 role 設定。準備私有 S3 bucket，不要公開執行檔；以下使用 `s3://<BUCKET>/pingpong/releases/v1/pingpong`。每次發布請使用新的版本路徑，並限制誰能上傳或覆寫物件。
2. 在 EC2 的 instance role 保留原有 DynamoDB 權限，並附加 AWS managed policy `AmazonSSMManagedInstanceCore`。另外附加以下 S3 讀取 policy，將 `<BUCKET>` 替換為實際名稱；這只允許讀取此應用程式的發布檔：

   ```json
   {
     "Version": "2012-10-17",
     "Statement": [
       {
         "Effect": "Allow",
         "Action": "s3:GetObject",
         "Resource": "arn:aws:s3:::<BUCKET>/pingpong/releases/*"
       }
     ]
   }
   ```

   若物件使用客戶管理的 KMS 金鑰加密，還需適當的 `kms:Decrypt` 權限及金鑰政策。bucket policy、組織 SCP 等也不能拒絕所需存取。
3. 確認 EC2 已安裝並執行 SSM Agent 和 AWS CLI，並在 Systems Manager 的 **Managed nodes** 顯示為 `Online`。EC2 必須能連到 SSM 與 S3；私有子網可透過 NAT 或適當的 VPC endpoints、路由和 DNS 連線。若節點未上線，先檢查 instance role、Agent 與網路。
4. 操作人員需要上傳指定 S3 路徑、查看受管節點及對目標執行和查看 Run Command 的權限。限制可用的 instance、SSM document 和上傳路徑；Linux 上的 `AWS-RunShellScript` 通常以 root 執行，能下指令或替換執行檔的人相當於能控制該主機。不要使用 root 帳號或把 access key 放到 EC2。

**上傳發布檔**

依 11.2 在本機建立符合 EC2 架構的 Linux 執行檔。確認 build 成功後，在已登入正確 AWS 帳號的 PowerShell 執行；替換 bucket 和版本，並先確認不會覆寫既有物件：

```powershell
Get-FileHash .\pingpong-linux-amd64 -Algorithm SHA256
aws s3 cp .\pingpong-linux-amd64 s3://<BUCKET>/pingpong/releases/v1/pingpong
```

確認上傳成功，記下 `Get-FileHash` 的 `Hash` 值，稍後從可信管道填入部署指令。此值可確認下載檔案與本機建置檔一致；也必須保護發布檔和雜湊值，避免兩者都被竄改。

**首次建立 systemd 服務**

若先前已移除服務，先到 Systems Manager → **Run Command** → **Run command**，選 `AWS-RunShellScript` 和目標 EC2。確認不存在需要保留的同名服務後，將以下指令貼入 Commands；先替換 region 和表名：

```sh
set -eu
test ! -e /etc/systemd/system/pingpong.service || { echo "pingpong.service already exists; inspect it first" >&2; exit 1; }
cat > /etc/systemd/system/pingpong.service <<'EOF'
[Unit]
Description=PingPong Go server
After=network-online.target
Wants=network-online.target

[Service]
User=ec2-user
Environment=ENV_MODE=aws
Environment=AWS_REGION=ap-northeast-3
Environment=DYNAMODB_TABLE_NAME=PingCounts
ExecStart=/usr/local/bin/pingpong
Restart=on-failure

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
```

執行後在 Run Command 查看目標節點的狀態及輸出，確認成功。若服務已存在，先檢查其 `ExecStart`、環境變數和用途；不要直接覆寫。後續只更新執行檔時，不必重建服務或執行 `daemon-reload`。

**部署或更新**

再次使用 `AWS-RunShellScript` 對同一個 EC2 執行以下指令，將 bucket、版本及 `<SHA256>` 替換為剛上傳的值。Linux 上 Run Command 通常以 root 執行，因此此處不需要 `sudo`：

```sh
set -eu
tmp=$(mktemp /tmp/pingpong.XXXXXXXX)
trap 'rm -f "$tmp"' EXIT
aws s3 cp s3://<BUCKET>/pingpong/releases/v1/pingpong "$tmp"
printf '%s  %s\n' '<SHA256>' "$tmp" | sha256sum -c -
systemctl stop pingpong.service
install -m 755 "$tmp" /usr/local/bin/pingpong
systemctl enable --now pingpong.service
systemctl is-active --quiet pingpong.service
curl -fsS --retry 5 --retry-connrefused --retry-delay 1 --max-time 5 http://127.0.0.1:8080/ping
```

在 Run Command 查看節點的執行狀態與輸出；最後一個 `curl` 應回傳 JSON，且會增加 DynamoDB 計數。下載和雜湊驗證成功後才會停止服務；停止後若安裝或啟動失敗，服務可能保持停止，這個範例不會自動回滾。保留可信的舊版本，必要時用舊版本路徑與雜湊重新部署；重啟會中斷現有 WebSocket 連線。服務檔若曾修改，先執行 `systemctl daemon-reload`。

此處的本機測試假設 AWS 模式下的程式監聽 `8080`。若執行檔的監聽位址或埠號不同，請依實際設定調整；若使用 Nginx，後端埠與 Nginx 監聽埠不能衝突。若直接對外監聽，入站來源仍應限制為自己的公網 IP，且本範例沒有 TLS 或應用程式驗證。

**從本機腳本部署**

先完成上述事前準備及首次建立 systemd 服務，並確認 EC2 是 Linux x86_64、服務的 `ExecStart` 是 `/usr/local/bin/pingpong`。以下腳本建置 Linux amd64 執行檔、上傳新的 S3 版本，再透過 SSM 執行與上節相同的雜湊驗證、安裝和本機測試；不會建立或修改 systemd 服務檔。腳本每次產生新的 S3 路徑，應定期檢查及清理不再需要的版本。

本機需要 Go、AWS CLI v2 和可用的 AWS 登入身分；Python 腳本需 Python 3.8 以上，Linux 的 Bash 腳本另需 Bash、Python 3 與 `sha256sum`。依 11.2 確認目前的 AWS 帳號，若使用 IAM Identity Center，先執行 `aws sso login`。操作人員需能上傳指定 S3 路徑、執行 `ssm:SendCommand` 和 `ssm:GetCommandInvocation`；EC2 instance role 仍需上述 SSM、S3 和 DynamoDB 權限。腳本上傳至 `pingpong/releases/`；若現有 IAM policy 僅允許其他路徑（例如 `go/releases/`），需由管理者授權正確路徑。

在專案根目錄執行，將範例值換成自己的 bucket、EC2 instance ID 和 region：

跨平台 Python 腳本（Windows 使用 `python`，Linux 使用 `python3`）：

```powershell
python .\scripts\deploy.py --bucket "<BUCKET>" --instance-id "<INSTANCE_ID>" --region "ap-northeast-3"
```

```sh
python3 scripts/deploy.py --bucket <BUCKET> --instance-id <INSTANCE_ID> --region ap-northeast-3
```

Python 腳本只使用標準函式庫，並呼叫本機 Go 和 AWS CLI；遠端仍使用同目錄的 `deploy-remote.sh` 作為 SSM 指令範本。本機建置使用獨立的環境變數，不會變更目前終端機設定。

也可使用原有的平台專用腳本：

Windows PowerShell：

```powershell
.\scripts\deploy.ps1 -Bucket "<BUCKET>" -InstanceId "<INSTANCE_ID>" -Region "ap-northeast-3"
```

Linux：

```sh
bash scripts/deploy.sh <BUCKET> <INSTANCE_ID> ap-northeast-3
```

Linux 指令中的 `<BUCKET>`、`<INSTANCE_ID>` 要連同尖括號一起換成實際值。腳本會顯示 S3 路徑及 SSM command ID，並等待結果及顯示命令輸出；AWS CLI waiter 約等待 100 秒，超時不代表遠端命令已停止。若失敗或超時，先使用 command ID 查詢狀態，不要立刻重試，以免重複部署：

```sh
aws ssm get-command-invocation --command-id <COMMAND_ID> --instance-id <INSTANCE_ID> --region ap-northeast-3
```

替換尖括號及內容；也可到 Systems Manager 的 Run Command 查看結果。部署會中斷現有 WebSocket 連線，失敗時不會自動回滾；`/ping` 測試會更新 DynamoDB 計數。腳本預設測試 EC2 本機 `8080`，請確認實際執行檔監聽設定一致。Windows 腳本會還原目前 PowerShell 的 Go 環境變數；Linux 腳本只對建置指令設定這些變數。

### 11.4 ECS Fargate：容器部署

此範例建立一個 service、維持一個 task，直接透過 task 的公網 IP 測試，**不建立 ALB**。task 被替換時 IP 會改變；這是最小教學配置，非正式環境架構。

#### 建立映像

在開發電腦建立一個專用空目錄，例如專案根目錄下的 `deploy-example`；不要將任何私鑰、AWS 憑證或不相關檔案放進 build context。把 11.2 建好的 `pingpong-linux-amd64` 複製為該目錄中的 `pingpong`：

```powershell
New-Item -ItemType Directory -Path .\deploy-example
Copy-Item .\pingpong-linux-amd64 .\deploy-example\pingpong
```

在 `deploy-example` 建立 `Dockerfile.app`：

```dockerfile
FROM public.ecr.aws/amazonlinux/amazonlinux:2023
RUN dnf install -y ca-certificates && dnf clean all
COPY --chmod=755 pingpong /usr/local/bin/pingpong
USER 65534:65534
CMD ["/usr/local/bin/pingpong"]
```

在同一目錄建立 `pingpong.conf`，內容使用 11.3 的 Nginx 設定（包含 `map` 與 `server`）；再建立 `Dockerfile.proxy`：

```dockerfile
FROM nginx:stable-alpine
COPY pingpong.conf /etc/nginx/conf.d/pingpong.conf
```

在 ECR 主控台建立兩個 **private** repository：`pingpong-app`、`pingpong-proxy`。若已存在，先確認擁有權與用途。開發電腦須能連 Docker daemon、ECR 和基底映像 registry。以下在 PowerShell 將帳號和 region 換成自己的；確認每一步成功後再執行下一步：

```powershell
$AccountId = "<ACCOUNT_ID>"
$Region = "ap-northeast-3"
$Registry = "$AccountId.dkr.ecr.$Region.amazonaws.com"
aws ecr get-login-password --region $Region | docker login --username AWS --password-stdin $Registry
docker build --platform linux/amd64 -f .\deploy-example\Dockerfile.app -t "${Registry}/pingpong-app:v1" .\deploy-example
docker build --platform linux/amd64 -f .\deploy-example\Dockerfile.proxy -t "${Registry}/pingpong-proxy:v1" .\deploy-example
docker push "${Registry}/pingpong-app:v1"
docker push "${Registry}/pingpong-proxy:v1"
```

兩個 repository 都應在 ECR 主控台看到 `v1`。部署更新時使用新 tag、更新 task definition revision 並重新部署 service；正式使用時建議固定映像 digest，避免 tag 對應內容改變。

#### 建立 ECS task definition

1. 在 CloudWatch Logs 建立 log group `/ecs/pingpong`，設定合適的保留天數；log group 與 task 位於相同 region。
2. 在 ECS 主控台建立 task definition，選 **Fargate**、Linux、`X86_64`、network mode `awsvpc`，task size 例如 **0.25 vCPU / 0.5 GB**。task role 選 `PingPongTaskRole`；execution role 選 `ecsTaskExecutionRole`。
3. 加入兩個 **essential** container：

   | 欄位 | `app` 容器 | `proxy` 容器 |
   | --- | --- | --- |
   | Image URI | `<ACCOUNT_ID>.dkr.ecr.<REGION>.amazonaws.com/pingpong-app:v1` | `<ACCOUNT_ID>.dkr.ecr.<REGION>.amazonaws.com/pingpong-proxy:v1` |
   | Port mapping | 不需對外 mapping | TCP container port `8080` |
   | 環境變數 | `ENV_MODE=aws`、`AWS_REGION=<REGION>`、`DYNAMODB_TABLE_NAME=PingCounts` | 無 |
   | Log driver | `awslogs` | `awslogs` |
   | Log group | `/ecs/pingpong` | `/ecs/pingpong` |
   | Log region／stream prefix | 實際 region／`app` | 實際 region／`proxy` |

   Fargate 的 host port 若需要填寫，使用與 container port 相同的 `8080`。app 不需要把 `8081` 發布到 task 網路，proxy 在同一 task 中即可連線。
4. 檢查 task 與 execution role 沒有選反，儲存並建立 task definition revision。

#### 建立 ECS cluster 與 service

1. 在 ECS 建立 cluster，選擇 Fargate infrastructure。建立一個 service，選剛建立的 task definition、Fargate，desired tasks 設 `1`，不使用 load balancer。
2. 選擇 VPC 中有 `0.0.0.0/0 → Internet Gateway` 路由的 public subnet，並啟用 task 的 **Public IP**。需要有網路路徑拉取 ECR 映像、寫入 CloudWatch Logs、存取 DynamoDB；私有 subnet 則另需 NAT 或適當的 VPC endpoints、路由與 DNS。
3. 建立 task 專用 security group，入站只允許自己的公網 IP `/32` 連 TCP `8080`；不開放 `8081`，並允許必要的 outbound。確認 subnet network ACL 未阻擋流量。
4. 建立 service，等待 deployment 穩定及 task 為 **RUNNING**。在 ECS 的 task 詳細資料中查看 Networking / ENI 的 public IPv4；若主控台未直接顯示，可點入對應 ENI 查看。task 重建後需重新查詢。

從開發電腦依 11.5 測試 `TASK_PUBLIC_IP:8080`。若 task 一直停止，查看 ECS service Events、stopped task 的 stopped reason 及 CloudWatch `/ecs/pingpong`；常見原因是 execution role、映像 URI、CPU 架構、網路或 log group 錯誤。RUNNING 不代表 DynamoDB 已成功連線，仍須實際測試 `/ping`。

### 11.5 從開發電腦驗證 HTTP 和 WebSocket

在安全群組允許的 Windows 電腦開啟 PowerShell，將 IP 換成目前 EC2 或 Fargate task 的公網 IPv4：

```powershell
$Server = "<PUBLIC_IP>:8080"
Invoke-RestMethod -Uri "http://$Server/ping"
```

預期回傳 `status: ok`；每次成功請求都會遞增雲端資料表中當前 UTC 小時的計數。

第 9 節的 `client_test/client.js` 目前將 URL 寫死在本機，因此不能直接連線雲端。可用 Node.js 22.4 以上版本，在 PowerShell 執行以下**一次性**測試：

```powershell
@'
const ws = new WebSocket(`ws://${process.argv[2]}/ws`);
ws.addEventListener('open', () => ws.send('hello from AWS test'));
ws.addEventListener('message', event => { console.log(event.data); ws.close(1000); });
ws.addEventListener('error', () => { console.error('WebSocket connection failed'); process.exitCode = 1; });
ws.addEventListener('close', event => { if (event.code !== 1000) process.exitCode = 1; });
'@ | node - $Server
```

預期收到含 `message: "hello from AWS test"` 的 JSON；計數與 HTTP 共用。如果 HTTP 成功但 WebSocket 失敗，檢查 Nginx 的 `Upgrade`／`Connection` 設定和 proxy log。若是連線 timeout，確認 IP、security group、路由及服務；若 API 回傳 500，查看 Go log 中的 DynamoDB 錯誤。不要公開貼上憑證或敏感 log。

### 11.6 正式化與清理

* 本範例的 HTTP 和 WebSocket 均無加密、無應用程式身分驗證，且使用單一 EC2 或 task，不提供高可用。正式使用應先設計驗證與授權、TLS（`https://`／`wss://`）、監控、連線重試及部署策略。
* Fargate 若使用 ALB，task target group 要使用 **IP** target type，並將 task 的 8080 入站來源限為 ALB security group。ALB 支援 WebSocket，但仍要評估 idle timeout 和連線中斷。注意目前 `/ping` **每次呼叫都會寫入 DynamoDB**，不適合不加評估就拿來做頻繁健康檢查；正式使用應設計不改變計數的 health endpoint。
* 測試完成後，先確認資源屬於本次練習，再將 ECS service desired count 設為 0 並刪除 service／cluster、終止測試 EC2，檢查相關 EBS、public IP、ECR 映像、CloudWatch log group、security group 和 IAM role／policy 是否仍需要。若不再需要本次專用 DynamoDB 表，確認資料可刪除且沒有其他使用者後再刪除；刪表會永久移除資料。停止 EC2 不一定停止所有費用；檢查帳單。

參考：[EC2 IAM roles](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/iam-roles-for-amazon-ec2.html)、[ECS task role](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-iam-roles.html)、[ECS execution role](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html)、[Fargate 網路](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/fargate-task-networking.html)、[推送 ECR 映像](https://docs.aws.amazon.com/AmazonECR/latest/userguide/docker-push-ecr-image.html)、[ALB WebSocket](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/load-balancer-listeners.html)。