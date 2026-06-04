package shared

import(
	"net/http"
	"encoding/json"
)

func WriteErrorHTTP(w http.ResponseWriter, statusCode int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(NewErrorResponse(statusCode, msg))
}