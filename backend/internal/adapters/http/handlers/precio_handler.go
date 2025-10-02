package handlers

import (
	"net/http"

	"github.com/mvial/dvhpro-backend/internal/application/services"
)

type PrecioHandler struct {
	precioService *services.PrecioService
}

func NewPrecioHandler(precioService *services.PrecioService) *PrecioHandler {
	return &PrecioHandler{precioService: precioService}
}

func (h *PrecioHandler) GetVidrios(w http.ResponseWriter, r *http.Request) {
	vidrios, err := h.precioService.ObtenerVidrios(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, vidrios)
}

func (h *PrecioHandler) GetSeparadores(w http.ResponseWriter, r *http.Request) {
	separadores, err := h.precioService.ObtenerSeparadores(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, separadores)
}

func (h *PrecioHandler) GetPulidos(w http.ResponseWriter, r *http.Request) {
	pulidos, err := h.precioService.ObtenerPulidos(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, pulidos)
}

func (h *PrecioHandler) GetSellos(w http.ResponseWriter, r *http.Request) {
	sellos, err := h.precioService.ObtenerSellos(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, sellos)
}
