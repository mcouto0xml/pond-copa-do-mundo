package shared

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct{
	ErrorCode 	int 		`json:"error_code"`
	Message 	string		`json:"message"`
}

func WriteErrorHTTP(w http.ResponseWriter, statusCode int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{
		ErrorCode: statusCode,
		Message: msg,
	})
}