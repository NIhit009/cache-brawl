package helpers

import (
	"encoding/json"
	"net/http"
)

type apiSuccessResponse struct {
	Message string `json:"message"`
	Success bool `json:"success"`
	Data    interface{} `json:"data"`
}

type apiErrorResponse struct {
	Message string `json:"message"`
	Success bool `json:"success"`
}

func SuccessResponse(w http.ResponseWriter, code int, msg string, data interface{}) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	payload := apiSuccessResponse{
		Message: msg,
		Success: true,
		Data: data,
	}
	err := json.NewEncoder(w).Encode(payload)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	
}

func ErrorResponse(w http.ResponseWriter, code int, msg string) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	payload := apiErrorResponse{
		Message: msg,
		Success: false,
	}
	err := json.NewEncoder(w).Encode(payload)
	if err != nil {
		w.WriteHeader(500)
		return
	}
	
}