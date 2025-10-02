package entities

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/mvial/dvhpro-backend/pkg/money"
)

type PrecioVidrio struct {
	ID         uuid.UUID
	TipoVidrio string
	GrosorMM   decimal.Decimal
	PrecioM2   money.Money
	Activo     bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type PrecioSeparador struct {
	ID        uuid.UUID
	EspesorMM decimal.Decimal
	Color     string
	PrecioML  money.Money
	Activo    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type PrecioPulido struct {
	ID         uuid.UUID
	TipoPulido string
	PrecioML   money.Money
	Activo     bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type PrecioSello struct {
	ID        uuid.UUID
	TipoSello string // "primario" o "secundario"
	Subtipo   string
	PrecioML  money.Money
	Activo    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
