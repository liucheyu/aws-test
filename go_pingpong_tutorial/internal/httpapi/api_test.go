package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// Mutex protects fakeCounter 的共用欄位，避免並行 handler 同時讀寫造成 data race。
type fakeCounter struct {
	mu    sync.Mutex
	count int64
	calls int
	err   error
}

func (f *fakeCounter) Increment(_ context.Context, _ time.Time) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.err != nil {
		return 0, f.err
	}
	f.count++
	return f.count, nil
}

func (f *fakeCounter) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// go test 會執行名稱以 Test 開頭、接收 *testing.T 的測試函式。
func TestPingRouteReturnsCounterResponse(t *testing.T) {
	counter := &fakeCounter{}
	rec := httptest.NewRecorder()

	NewHandler(counter).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ping", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var result response
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if result.Status != "ok" || result.Message != nil || result.CountPerHour != 1 {
		t.Fatalf("unexpected response: %+v", result)
	}
	if _, err := time.Parse(time.RFC3339, result.Timestamp); err != nil {
		t.Fatalf("invalid timestamp %q: %v", result.Timestamp, err)
	}
}

func TestWebSocketEchoesTextMessagesForMultipleClients(t *testing.T) {
	counter := &fakeCounter{}
	server := httptest.NewServer(NewHandler(counter))
	defer server.Close()

	connections := make([]*websocket.Conn, 2)
	for i := range connections {
		url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
		conn, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			t.Fatalf("connect WebSocket client %d: %v", i, err)
		}
		connections[i] = conn
		defer conn.Close()
	}

	var wait sync.WaitGroup
	errs := make(chan error, len(connections))
	messages := []string{"message-1", "message-2"}
	for i, conn := range connections {
		if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatalf("set WebSocket read deadline: %v", err)
		}
		wait.Add(1)
		go func(conn *websocket.Conn, message string) {
			// go 關鍵字會啟動 goroutine，讓每個 client 可與其他 client 並行測試。
			defer wait.Done()
			if err := conn.WriteMessage(websocket.TextMessage, []byte(message)); err != nil {
				errs <- err
				return
			}
			var result response
			if err := conn.ReadJSON(&result); err != nil {
				errs <- err
				return
			}
			if result.Status != "ok" || result.Message == nil || *result.Message != message {
				errs <- errors.New("response did not echo the text message")
				return
			}
			if result.CountPerHour < 1 || result.CountPerHour > int64(len(connections)) {
				errs <- errors.New("unexpected shared hourly count")
			}
		}(conn, messages[i])
	}

	wait.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("WebSocket client failed: %v", err)
	}
	if got := counter.callCount(); got != len(connections) {
		t.Errorf("counter calls = %d, want %d", got, len(connections))
	}
}

func TestRoutesRejectUnsupportedMethodsAndPaths(t *testing.T) {
	counter := &fakeCounter{}
	handler := NewHandler(counter)
	tests := []struct {
		name   string
		method string
		path   string
		status int
	}{
		{name: "POST ping", method: http.MethodPost, path: "/ping", status: http.StatusMethodNotAllowed},
		{name: "HEAD ping", method: http.MethodHead, path: "/ping", status: http.StatusMethodNotAllowed},
		{name: "POST websocket", method: http.MethodPost, path: "/ws", status: http.StatusMethodNotAllowed},
		{name: "unknown path", method: http.MethodGet, path: "/other", status: http.StatusNotFound},
		{name: "trailing slash", method: http.MethodGet, path: "/ping/", status: http.StatusNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(test.method, test.path, nil))
			if rec.Code != test.status {
				t.Fatalf("status = %d, want %d", rec.Code, test.status)
			}
		})
	}
	if got := counter.callCount(); got != 0 {
		t.Fatalf("counter calls = %d, want 0", got)
	}
}

func TestWebSocketRejectsBinaryMessages(t *testing.T) {
	counter := &fakeCounter{}
	server := httptest.NewServer(NewHandler(counter))
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("connect WebSocket client: %v", err)
	}
	defer conn.Close()

	if err := conn.WriteMessage(websocket.BinaryMessage, []byte{1, 2, 3}); err != nil {
		t.Fatalf("send binary message: %v", err)
	}
	_, _, err = conn.ReadMessage()
	if !websocket.IsCloseError(err, websocket.CloseUnsupportedData) {
		t.Fatalf("close error = %v, want unsupported data", err)
	}
	if got := counter.callCount(); got != 0 {
		t.Fatalf("counter calls = %d, want 0", got)
	}
}

func TestWebSocketClosesWhenCounterFails(t *testing.T) {
	counter := &fakeCounter{err: errors.New("counter unavailable")}
	server := httptest.NewServer(NewHandler(counter))
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("connect WebSocket client: %v", err)
	}
	defer conn.Close()

	if err := conn.WriteMessage(websocket.TextMessage, []byte("hello")); err != nil {
		t.Fatalf("send message: %v", err)
	}
	_, _, err = conn.ReadMessage()
	if !websocket.IsCloseError(err, websocket.CloseInternalServerErr) {
		t.Fatalf("close error = %v, want WebSocket internal server error", err)
	}
}
