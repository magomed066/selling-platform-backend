package request

import (
	"encoding/json"
	"net/http"
)

type result struct {
	Success bool   `json:"success,omitempty"`
	Data    any    `json:"data"`
	Error   string `json:"error,omitempty"`
}

func WriteResponse(w http.ResponseWriter, status int, data any) error {
	writeConfig(w, status)

	return json.NewEncoder(w).Encode(result{
		Success: true,
		Data:    data,
	})
}

func writeConfig(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
}
