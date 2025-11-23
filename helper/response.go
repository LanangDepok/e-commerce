package helper

import (
	"encoding/json"
	"net/http"

	"github.com/LanangDepok/e-commerce/model/dto"
)

func SuccessResponse(w http.ResponseWriter, message string, data interface{}) {
	response := dto.Response{
		Status:  "success",
		Message: message,
		Data:    data,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func ErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	response := dto.Response{
		Status:  "error",
		Message: message,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}
