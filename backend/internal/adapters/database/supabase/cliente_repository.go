package supabase

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mvial/dvhpro-backend/internal/domain/entities"
	"github.com/mvial/dvhpro-backend/internal/ports/repositories"
)

type SupabaseClienteRepository struct {
	db *pgxpool.Pool
}

func NewSupabaseClienteRepository(db *pgxpool.Pool) repositories.ClienteRepository {
	return &SupabaseClienteRepository{db: db}
}

func (r *SupabaseClienteRepository) Create(ctx context.Context, cliente *entities.Cliente) error {
	query := `
		INSERT INTO clientes (id, nombre, email, telefono, empresa, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(ctx, query,
		cliente.ID,
		cliente.Nombre,
		cliente.Email,
		cliente.Telefono,
		cliente.Empresa,
		cliente.CreatedAt,
		cliente.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("error creating cliente: %w", err)
	}

	return nil
}

func (r *SupabaseClienteRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Cliente, error) {
	query := `
		SELECT id, nombre, email, telefono, empresa, created_at, updated_at
		FROM clientes
		WHERE id = $1
	`

	var c entities.Cliente
	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID,
		&c.Nombre,
		&c.Email,
		&c.Telefono,
		&c.Empresa,
		&c.CreatedAt,
		&c.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("error getting cliente by id: %w", err)
	}

	return &c, nil
}

func (r *SupabaseClienteRepository) List(ctx context.Context, filters repositories.ClienteFilters) ([]*entities.Cliente, int, error) {
	// Query base
	queryBuilder := strings.Builder{}
	queryBuilder.WriteString(`
		SELECT id, nombre, email, telefono, empresa, created_at, updated_at
		FROM clientes
	`)

	// Agregar filtros
	var args []interface{}
	argIndex := 1

	if filters.Query != "" {
		queryBuilder.WriteString(fmt.Sprintf(`
			WHERE nombre ILIKE $%d OR empresa ILIKE $%d
		`, argIndex, argIndex))
		args = append(args, "%"+filters.Query+"%")
		argIndex++
	}

	// Orden
	queryBuilder.WriteString(`
		ORDER BY created_at DESC
	`)

	// Paginación
	if filters.Limit > 0 {
		queryBuilder.WriteString(fmt.Sprintf(" LIMIT $%d", argIndex))
		args = append(args, filters.Limit)
		argIndex++
	}

	if filters.Offset > 0 {
		queryBuilder.WriteString(fmt.Sprintf(" OFFSET $%d", argIndex))
		args = append(args, filters.Offset)
		argIndex++
	}

	// Ejecutar query
	rows, err := r.db.Query(ctx, queryBuilder.String(), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("error listing clientes: %w", err)
	}
	defer rows.Close()

	// Inicializar como slice vacío en lugar de nil para que JSON devuelva [] en lugar de null
	clientes := make([]*entities.Cliente, 0)
	for rows.Next() {
		var c entities.Cliente
		if err := rows.Scan(
			&c.ID,
			&c.Nombre,
			&c.Email,
			&c.Telefono,
			&c.Empresa,
			&c.CreatedAt,
			&c.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("error scanning cliente: %w", err)
		}
		clientes = append(clientes, &c)
	}

	// Contar total
	countQuery := "SELECT COUNT(*) FROM clientes"
	var countArgs []interface{}

	if filters.Query != "" {
		countQuery += " WHERE nombre ILIKE $1 OR empresa ILIKE $1"
		countArgs = append(countArgs, "%"+filters.Query+"%")
	}

	var total int
	err = r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error counting clientes: %w", err)
	}

	return clientes, total, nil
}

func (r *SupabaseClienteRepository) Update(ctx context.Context, cliente *entities.Cliente) error {
	query := `
		UPDATE clientes
		SET nombre = $2, email = $3, telefono = $4, empresa = $5, updated_at = $6
		WHERE id = $1
	`

	_, err := r.db.Exec(ctx, query,
		cliente.ID,
		cliente.Nombre,
		cliente.Email,
		cliente.Telefono,
		cliente.Empresa,
		cliente.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("error updating cliente: %w", err)
	}

	return nil
}
