package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mvial/dvhpro-backend/internal/application/dto"
	"github.com/mvial/dvhpro-backend/internal/application/services"
	"github.com/mvial/dvhpro-backend/internal/ports/repositories"
	"github.com/mvial/dvhpro-backend/pkg/validator"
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

	// Validar request
	if err := validator.Validate(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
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

func (h *CotizacionHandler) List(w http.ResponseWriter, r *http.Request) {
	// Obtener parámetros de query
	query := r.URL.Query()

	// Parsear filtros
	var clienteID *uuid.UUID
	if clienteIDStr := query.Get("cliente_id"); clienteIDStr != "" {
		id, err := uuid.Parse(clienteIDStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "Invalid cliente_id format")
			return
		}
		clienteID = &id
	}

	var estado *string
	if estadoStr := query.Get("estado"); estadoStr != "" {
		estado = &estadoStr
	}

	// Parsear paginación
	limit := 50 // default
	if limitStr := query.Get("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
			if limit > 100 {
				limit = 100 // máximo
			}
		}
	}

	offset := 0
	if offsetStr := query.Get("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	// Construir filtros
	filters := repositories.CotizacionFilters{
		ClienteID: clienteID,
		Estado:    estado,
		Limit:     limit,
		Offset:    offset,
	}

	// Listar cotizaciones
	cotizaciones, total, err := h.cotizacionService.ListarCotizaciones(r.Context(), filters)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Construir respuesta
	response := map[string]interface{}{
		"data":   cotizaciones,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	}

	respondJSON(w, http.StatusOK, response)
}
