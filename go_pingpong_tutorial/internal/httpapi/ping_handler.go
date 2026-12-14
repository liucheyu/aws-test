package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
)

func (api *API) handlePing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	result, err := api.newResponse(r.Context(), nil)
	if err != nil {
		log.Printf("increment hourly ping count: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("write ping response: %v", err)
	}
}
