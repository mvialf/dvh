package dto

import (
	"github.com/google/uuid"
)

type ClienteResponse struct {
	ID       uuid.UUID `json:"id"`
	Nombre   string    `json:"nombre"`
	Email    string    `json:"email"`
	Telefono string    `json:"telefono"`
	Empresa  string    `json:"empresa"`
}

type CreateClienteRequest struct {
	Nombre   string `json:"nombre" validate:"required"`
	Email    string `json:"email" validate:"email"`
	Telefono string `json:"telefono"`
	Empresa  string `json:"empresa"`
}

type UpdateClienteRequest struct {
	Nombre   string `json:"nombre"`
	Email    string `json:"email" validate:"email"`
	Telefono string `json:"telefono"`
	Empresa  string `json:"empresa"`
}

type ListClientesResponse struct {
	Data  []ClienteResponse `json:"data"`
	Total int               `json:"total"`
}
