package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
)

// отправляет JSON-ответ с заданным статусом
func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("http: write json error: %v", err)
	}
}

// отправляет JSON-ошибку с заданным статусом и сообщением
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]string{
		"error":   http.StatusText(status),
		"message": message,
	})
}

// отправляет 404 Not Found
func NotFound(w http.ResponseWriter, message string) {
	Error(w, http.StatusNotFound, message)
}

// отправляет 500 Internal Server Error
func InternalServerError(w http.ResponseWriter, err error) {
	log.Printf("http: 500 internal error: %v", err)
	Error(w, http.StatusInternalServerError, "internal server error")
}

// отправляет 400 Bad Request
func BadRequest(w http.ResponseWriter, message string) {
	Error(w, http.StatusBadRequest, message)
}

type HealthResponse struct {
	Status string `json:"status"`
	DB     string `json:"db"`
	Cache  string `json:"cache,omitempty"`
	Error  string `json:"error,omitempty"`
}
