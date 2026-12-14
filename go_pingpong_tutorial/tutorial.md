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

資料表已存在時不要再次建立。程式使用本地 endpoint `http://localhost:8000`、region `ap-northeast-3` 及僅供 DynamoDB Local 使用的 `local` 測試憑證；不要將這組憑證用於 AWS 雲端服務。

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

先依第 8 節啟動 Go server，然後使用 Node.js 22.4 以上版本連線。在 Windows PowerShell 執行：

```powershell
node -e "const ws = new WebSocket('ws://localhost:8081/ws'); ws.addEventListener('open', () => ws.send('hello')); ws.addEventListener('message', event => { console.log(event.data); ws.close(); });"
```

macOS / Linux：

```sh
node -e 'const ws = new WebSocket("ws://localhost:8081/ws"); ws.addEventListener("open", () => ws.send("hello")); ws.addEventListener("message", event => { console.log(event.data); ws.close(); });'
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