package request

import (
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
)

type result struct {
	Success bool   `json:"success,omitempty"`
	Data    any    `json:"data"`
	Error   string `json:"error,omitempty"`
}

var Validate = validator.New(validator.WithRequiredStructEnabled())

func WriteResponse(w http.ResponseWriter, status int, data any) error {
	writeConfig(w, status)

	return json.NewEncoder(w).Encode(result{
		Success: true,
		Data:    data,
	})
}

func ReadJson(w http.ResponseWriter, r *http.Request, data any) error {
	maxBytes := 1_048_578 // 1mb
	r.Body = http.MaxBytesReader(w, r.Body, int64(maxBytes))

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	return decoder.Decode(data)
}

func WriteJSONError(w http.ResponseWriter, status int, message string) error {
	writeConfig(w, status)

	return json.NewEncoder(w).Encode(result{
		Success: false,
		Data:    nil,
		Error:   message,
	})
}

func writeConfig(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
}
