package res

import (
	"encoding/json"
	"net/http"
)

func Json(data any, w http.ResponseWriter, statuscode int) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(statuscode)
	json.NewEncoder(w).Encode(data)
}
