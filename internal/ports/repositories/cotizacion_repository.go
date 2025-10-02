package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/mvial/dvhpro-backend/internal/domain/entities"
)

type CotizacionRepository interface {
	Create(ctx context.Context, cotizacion *entities.Cotizacion) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Cotizacion, error)
	List(ctx context.Context, filters CotizacionFilters) ([]*entities.Cotizacion, int, error)
	Update(ctx context.Context, cotizacion *entities.Cotizacion) error
}

type CotizacionFilters struct {
	ClienteID *uuid.UUID
	Estado    *string
	Limit     int
	Offset    int
}
