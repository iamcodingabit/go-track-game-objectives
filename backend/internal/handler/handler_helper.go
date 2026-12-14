package handler

import (
	"encoding/json"
	"net/http"
)

func writeResponse(w http.ResponseWriter, content any){
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(content)
}