package httpapi

import (
	"log"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/gorilla/websocket"
)

const (
	maxMessageSize = 1 << 20
	writeWait      = 10 * time.Second
)

func (api *API) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	conn, err := api.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade WebSocket connection: %v", err)
		return
	}
	// 無論函式由哪個分支返回，都關閉已升級的連線。
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("close WebSocket connection: %v", err)
		}
	}()

	conn.SetReadLimit(maxMessageSize)
	for {
		messageType, payload, err := conn.ReadMessage()
		if err != nil {
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				log.Printf("read WebSocket message: %v", err)
			}
			return
		}
		if messageType != websocket.TextMessage {
			api.closeWebSocket(conn, websocket.CloseUnsupportedData, "text messages only")
			return
		}
		if !utf8.Valid(payload) {
			api.closeWebSocket(conn, websocket.CloseInvalidFramePayloadData, "message must be valid UTF-8")
			return
		}

		// 僅將通過格式驗證的文字訊息計數並回傳。
		message := string(payload)
		result, err := api.newResponse(r.Context(), &message)
		if err != nil {
			log.Printf("increment hourly ping count: %v", err)
			api.closeWebSocket(conn, websocket.CloseInternalServerErr, "internal server error")
			return
		}
		if err := conn.SetWriteDeadline(time.Now().Add(writeWait)); err != nil {
			log.Printf("set WebSocket write deadline: %v", err)
			return
		}
		if err := conn.WriteJSON(result); err != nil {
			log.Printf("write WebSocket response: %v", err)
			return
		}
	}
}

func (api *API) closeWebSocket(conn *websocket.Conn, code int, reason string) {
	deadline := time.Now().Add(writeWait)
	message := websocket.FormatCloseMessage(code, reason)
	if err := conn.WriteControl(websocket.CloseMessage, message, deadline); err != nil {
		log.Printf("send WebSocket close frame: %v", err)
	}
}
