package dto

import (
	"github.com/google/uuid"
)

type PrecioVidrioResponse struct {
	ID         uuid.UUID `json:"id"`
	TipoVidrio string    `json:"tipo_vidrio"`
	GrosorMM   string    `json:"grosor_mm"`
	PrecioM2   string    `json:"precio_m2"`
	Activo     bool      `json:"activo"`
}

type PrecioSeparadorResponse struct {
	ID        uuid.UUID `json:"id"`
	EspesorMM string    `json:"espesor_mm"`
	Color     string    `json:"color"`
	PrecioML  string    `json:"precio_ml"`
	Activo    bool      `json:"activo"`
}

type PrecioPulidoResponse struct {
	ID         uuid.UUID `json:"id"`
	TipoPulido string    `json:"tipo_pulido"`
	PrecioML   string    `json:"precio_ml"`
	Activo     bool      `json:"activo"`
}

type PrecioSelloResponse struct {
	ID        uuid.UUID `json:"id"`
	TipoSello string    `json:"tipo_sello"`
	Subtipo   string    `json:"subtipo"`
	PrecioML  string    `json:"precio_ml"`
	Activo    bool      `json:"activo"`
}
