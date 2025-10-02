package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/mvial/dvhpro-backend/internal/domain/entities"
)

type ClienteRepository interface {
	Create(ctx context.Context, cliente *entities.Cliente) error
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Cliente, error)
	List(ctx context.Context, filters ClienteFilters) ([]*entities.Cliente, int, error)
	Update(ctx context.Context, cliente *entities.Cliente) error
}

type ClienteFilters struct {
	Query  string // búsqueda por nombre o empresa
	Limit  int
	Offset int
}
