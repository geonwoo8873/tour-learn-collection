package api

import (
	"encoding/json"
	"http-server/handler"
	"log"
	"net/http"
)

func UserAPI(w http.ResponseWriter, r *http.Request) {
	if !handler.MethodError(w, r) {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"api":     "user",
		"status":  "success",
		"message": "User API",
	})

	log.Println("User API called")
}
