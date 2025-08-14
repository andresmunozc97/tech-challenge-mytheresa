package api

import (
	"encoding/json"
	"net/http"
)

type basicErrorResponse struct {
	Error string `json:"error"`
}

func OKResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "error encoding response", http.StatusInternalServerError)
	}
}

func ErrorResponse(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	errorMessage := basicErrorResponse{
		Error: message,
	}
	if err := json.NewEncoder(w).Encode(errorMessage); err != nil {
		http.Error(w, "error encoding response", http.StatusInternalServerError)
	}
}
