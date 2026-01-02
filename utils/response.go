package utils

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse adalah struct untuk response error yang konsisten
type ErrorResponse struct {
	Error string `json:"error"`
}

// WriteJSON menulis response JSON dengan status code tertentu
// Fungsi ini digunakan untuk semua response sukses
func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	// Set header Content-Type agar client tahu ini JSON
	w.Header().Set("Content-Type", "application/json")
	
	// Set HTTP status code (200, 201, 404, dll)
	w.WriteHeader(status)
	
	// Encode data ke JSON dan kirim ke response writer
	// json.NewEncoder akan otomatis convert struct ke JSON string
	json.NewEncoder(w).Encode(data)
}

// WriteError menulis response error JSON
// Fungsi ini khusus untuk error response agar format konsisten
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, ErrorResponse{Error: message})
}