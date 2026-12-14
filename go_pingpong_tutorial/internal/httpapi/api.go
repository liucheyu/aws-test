package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// Counter 以介面描述 HTTP handlers 需要的操作；Go 依方法集合隱式判定型別是否符合介面。
type Counter interface {
	Increment(context.Context, time.Time) (int64, error)
}

// struct 將相關欄位組成一個型別；欄位 tag 是 metadata，encoding/json 會讀取 json tag 決定 JSON 欄位名稱。
type response struct {
	Status string `json:"status"`
	// *string 是字串指標；指標的零值為 nil，encoding/json 會將 nil 指標編碼成 null。
	Message      *string `json:"message"`
	Timestamp    string  `json:"timestamp"`
	CountPerHour int64   `json:"countPerHour"`
}

type API struct {
	counter  Counter
	upgrader websocket.Upgrader
}

func NewHandler(counter Counter) http.Handler {
	api := &API{counter: counter}
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", api.handlePing)
	mux.HandleFunc("/ws", api.handleWebSocket)
	return mux
}

// Go 方法會在 func 與方法名稱之間宣告 receiver，讓函式與某個型別關聯。
func (api *API) newResponse(ctx context.Context, message *string) (response, error) {
	now := time.Now().UTC()
	count, err := api.counter.Increment(ctx, now)
	if err != nil {
		return response{}, err
	}
	return response{
		Status:       "ok",
		Message:      message,
		Timestamp:    now.Format(time.RFC3339),
		CountPerHour: count,
	}, nil
}
