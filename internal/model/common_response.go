package model

import (
	"encoding/json"
	"net/http"
)

type ApplicationResponse struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Errors  *ApplicationError `json:"error,omitempty"`
	Data    any               `json:"data,omitempty"`
}

func WriteResponse(w http.ResponseWriter, success bool, message string, data any, status int, appError *ApplicationError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	response := ApplicationResponse{
		Success: success,
		Message: message,
		Data:    data,
		Errors:  appError,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
