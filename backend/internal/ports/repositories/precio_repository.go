package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/mvial/dvhpro-backend/internal/domain/entities"
)

type PrecioRepository interface {
	// Vidrios
	GetVidrios(ctx context.Context) ([]*entities.PrecioVidrio, error)
	GetVidrioByID(ctx context.Context, id uuid.UUID) (*entities.PrecioVidrio, error)

	// Separadores
	GetSeparadores(ctx context.Context) ([]*entities.PrecioSeparador, error)
	GetSeparadorByID(ctx context.Context, id uuid.UUID) (*entities.PrecioSeparador, error)

	// Pulidos
	GetPulidos(ctx context.Context) ([]*entities.PrecioPulido, error)
	GetPulidoByID(ctx context.Context, id uuid.UUID) (*entities.PrecioPulido, error)

	// Sellos
	GetSellos(ctx context.Context) ([]*entities.PrecioSello, error)
	GetSelloByID(ctx context.Context, id uuid.UUID) (*entities.PrecioSello, error)
}
