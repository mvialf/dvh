package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/mvial/dvhpro-backend/internal/application/dto"
	"github.com/mvial/dvhpro-backend/pkg/errors"
)

// respondJSON escribe una respuesta JSON exitosa
func respondJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			http.Error(w, "Error encoding response", http.StatusInternalServerError)
		}
	}
}

// respondError escribe una respuesta de error simple
func respondError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := dto.ErrorResponse{
		Error: message,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Error encoding error response", http.StatusInternalServerError)
	}
}

// respondAppError escribe una respuesta de error estructurado usando AppError
func respondAppError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	if appErr, ok := err.(*errors.AppError); ok {
		w.WriteHeader(appErr.StatusCode)
		response := dto.ErrorResponse{
			Error:   appErr.Message,
			Code:    appErr.Code,
			Details: appErr.Details,
		}
		if encErr := json.NewEncoder(w).Encode(response); encErr != nil {
			http.Error(w, "Error encoding error response", http.StatusInternalServerError)
		}
		return
	}

	// Error genérico
	w.WriteHeader(http.StatusInternalServerError)
	response := dto.ErrorResponse{
		Error: "Internal server error",
		Code:  dto.CodeInternalError,
	}
	if encErr := json.NewEncoder(w).Encode(response); encErr != nil {
		http.Error(w, "Error encoding error response", http.StatusInternalServerError)
	}
}
