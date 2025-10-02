package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mvial/dvhpro-backend/internal/application/dto"
	"github.com/mvial/dvhpro-backend/internal/application/services"
	"github.com/mvial/dvhpro-backend/pkg/validator"
)

type ClienteHandler struct {
	clienteService *services.ClienteService
}

func NewClienteHandler(clienteService *services.ClienteService) *ClienteHandler {
	return &ClienteHandler{
		clienteService: clienteService,
	}
}

// Create maneja POST /api/v1/clientes
func (h *ClienteHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateClienteRequest

	// Decodificar request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validar request
	if err := validator.Validate(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Crear cliente
	cliente, err := h.clienteService.CrearCliente(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, cliente)
}

// GetByID maneja GET /api/v1/clientes/:id
func (h *ClienteHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// Obtener ID del path parameter
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	// Obtener cliente
	cliente, err := h.clienteService.ObtenerCliente(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Cliente no encontrado")
		return
	}

	respondJSON(w, http.StatusOK, cliente)
}

// List maneja GET /api/v1/clientes
func (h *ClienteHandler) List(w http.ResponseWriter, r *http.Request) {
	// Obtener query parameters
	query := r.URL.Query().Get("q")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	// Parsear paginación
	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	// Si no se especifica limit, usar default de 50
	if limit == 0 {
		limit = 50
	}

	// Listar clientes
	clientes, err := h.clienteService.ListarClientes(r.Context(), query, limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, clientes)
}

// Update maneja PUT /api/v1/clientes/:id
func (h *ClienteHandler) Update(w http.ResponseWriter, r *http.Request) {
	// Obtener ID del path parameter
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	// Decodificar request body
	var req dto.UpdateClienteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validar request
	if err := validator.Validate(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Actualizar cliente
	cliente, err := h.clienteService.ActualizarCliente(r.Context(), id, req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, cliente)
}
