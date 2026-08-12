package model

import (
	"encoding/json"
	"net/http"
)

type ApplicationError struct {
	Errors []ErrorDetail `json:"errors"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func NewApplicationError(code string, message string, field string) []ErrorDetail {
	return []ErrorDetail{{Code: code, Message: message, Field: field}}
}

func WriteErrorResponse(w http.ResponseWriter, code string, message string, field string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	response := NewApplicationError(code, message, field)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
