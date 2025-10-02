package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mvial/dvhpro-backend/internal/application/dto"
	"github.com/mvial/dvhpro-backend/internal/application/services"
)

type CotizacionHandler struct {
	cotizacionService *services.CotizacionService
}

func NewCotizacionHandler(cotizacionService *services.CotizacionService) *CotizacionHandler {
	return &CotizacionHandler{cotizacionService: cotizacionService}
}

func (h *CotizacionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateCotizacionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	cotizacion, err := h.cotizacionService.CrearCotizacion(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, cotizacion)
}

func (h *CotizacionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	cotizacion, err := h.cotizacionService.ObtenerCotizacion(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Cotización no encontrada")
		return
	}

	respondJSON(w, http.StatusOK, cotizacion)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
