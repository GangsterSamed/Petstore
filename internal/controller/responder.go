package controller

import (
	"encoding/json"
	"net/http"
)

// Responder определяет контракт для отправки HTTP-ответов
type Responder interface {
	RespondJSON(w http.ResponseWriter, status int, data interface{})
	RespondError(w http.ResponseWriter, status int, message string)
}

// JSONResponder отвечает за отправку JSON-ответов клиенту
type JSONResponder struct{}

func (jr JSONResponder) RespondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (jr JSONResponder) RespondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
