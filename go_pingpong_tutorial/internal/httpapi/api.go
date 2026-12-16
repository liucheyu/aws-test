package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

type Counter interface {
	Increment(context.Context, time.Time) (int64, error)
}

type response struct {
	Status string `json:"status"`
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
