package dto

import (
	"github.com/google/uuid"
)

type CreateCotizacionRequest struct {
	ClienteID         uuid.UUID `json:"cliente_id" validate:"required"`
	AnchoMM           int       `json:"ancho_mm" validate:"required,min=100,max=3000"`
	AltoMM            int       `json:"altura_mm" validate:"required,min=100,max=2000"`
	Vidrio1ID         uuid.UUID `json:"vidrio_1_id" validate:"required"`
	Vidrio2ID         uuid.UUID `json:"vidrio_2_id" validate:"required"`
	SeparadorID       uuid.UUID `json:"separador_id" validate:"required"`
	PulidoID          uuid.UUID `json:"pulido_id" validate:"required"`
	SelloPrimarioID   uuid.UUID `json:"sello_primario_id" validate:"required"`
	SelloSecundarioID uuid.UUID `json:"sello_secundario_id" validate:"required"`
	Notas             string    `json:"notas"`
}

type CotizacionResponse struct {
	ID               uuid.UUID        `json:"id"`
	NumeroCotizacion string           `json:"numero_cotizacion"`
	Cliente          ClienteResponse  `json:"cliente"`
	Dimensiones      DimensionesDTO   `json:"dimensiones"`
	Materiales       MaterialesDTO    `json:"materiales"`
	Costos           ResumenCostosDTO `json:"costos"`
	Estado           string           `json:"estado"`
	Notas            string           `json:"notas"`
	CreatedAt        string           `json:"created_at"`
	UpdatedAt        string           `json:"updated_at"`
}

type DimensionesDTO struct {
	AnchoMM     int    `json:"ancho_mm"`
	AltoMM      int    `json:"altura_mm"`
	AreaM2      string `json:"area_m2"`
	PerimetroML string `json:"perimetro_ml"`
}

type MaterialDTO struct {
	ID          uuid.UUID `json:"id"`
	Descripcion string    `json:"descripcion"`
	Precio      string    `json:"precio"`
}

type MaterialesDTO struct {
	Vidrio1         MaterialDTO `json:"vidrio_1"`
	Vidrio2         MaterialDTO `json:"vidrio_2"`
	Separador       MaterialDTO `json:"separador"`
	Pulido          MaterialDTO `json:"pulido"`
	SelloPrimario   MaterialDTO `json:"sello_primario"`
	SelloSecundario MaterialDTO `json:"sello_secundario"`
}

type CostoItemDTO struct {
	Concepto string `json:"concepto"`
	Cantidad string `json:"cantidad"`
	Unidad   string `json:"unidad"`
	Precio   string `json:"precio"`
	Total    string `json:"total"`
}

type ResumenCostosDTO struct {
	Items []CostoItemDTO `json:"items"`
	Total string         `json:"total"`
}
