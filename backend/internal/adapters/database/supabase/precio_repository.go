package supabase

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mvial/dvhpro-backend/internal/domain/entities"
	"github.com/mvial/dvhpro-backend/internal/ports/repositories"
)

type SupabasePrecioRepository struct {
	db *pgxpool.Pool
}

func NewSupabasePrecioRepository(db *pgxpool.Pool) repositories.PrecioRepository {
	return &SupabasePrecioRepository{db: db}
}

// Vidrios
func (r *SupabasePrecioRepository) GetVidrios(ctx context.Context) ([]*entities.PrecioVidrio, error) {
	query := `
		SELECT id, tipo_vidrio, grosor_mm, precio_m2, activo, created_at, updated_at
		FROM precios_vidrios
		WHERE activo = TRUE
		ORDER BY tipo_vidrio, grosor_mm
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error querying vidrios: %w", err)
	}
	defer rows.Close()

	// Inicializar como slice vacío en lugar de nil para que JSON devuelva [] en lugar de null
	vidrios := make([]*entities.PrecioVidrio, 0)
	for rows.Next() {
		var v entities.PrecioVidrio
		if err := rows.Scan(
			&v.ID, &v.TipoVidrio, &v.GrosorMM, &v.PrecioM2,
			&v.Activo, &v.CreatedAt, &v.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("error scanning vidrio: %w", err)
		}
		vidrios = append(vidrios, &v)
	}

	return vidrios, nil
}

func (r *SupabasePrecioRepository) GetVidrioByID(ctx context.Context, id uuid.UUID) (*entities.PrecioVidrio, error) {
	query := `
		SELECT id, tipo_vidrio, grosor_mm, precio_m2, activo, created_at, updated_at
		FROM precios_vidrios
		WHERE id = $1
	`

	var v entities.PrecioVidrio
	err := r.db.QueryRow(ctx, query, id).Scan(
		&v.ID, &v.TipoVidrio, &v.GrosorMM, &v.PrecioM2,
		&v.Activo, &v.CreatedAt, &v.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("error getting vidrio by id: %w", err)
	}

	return &v, nil
}

// Separadores
func (r *SupabasePrecioRepository) GetSeparadores(ctx context.Context) ([]*entities.PrecioSeparador, error) {
	query := `
		SELECT id, espesor_mm, color, precio_ml, activo, created_at, updated_at
		FROM precios_separadores
		WHERE activo = TRUE
		ORDER BY espesor_mm, color
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error querying separadores: %w", err)
	}
	defer rows.Close()

	// Inicializar como slice vacío en lugar de nil para que JSON devuelva [] en lugar de null
	separadores := make([]*entities.PrecioSeparador, 0)
	for rows.Next() {
		var s entities.PrecioSeparador
		if err := rows.Scan(
			&s.ID, &s.EspesorMM, &s.Color, &s.PrecioML,
			&s.Activo, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("error scanning separador: %w", err)
		}
		separadores = append(separadores, &s)
	}

	return separadores, nil
}

func (r *SupabasePrecioRepository) GetSeparadorByID(ctx context.Context, id uuid.UUID) (*entities.PrecioSeparador, error) {
	query := `
		SELECT id, espesor_mm, color, precio_ml, activo, created_at, updated_at
		FROM precios_separadores
		WHERE id = $1
	`

	var s entities.PrecioSeparador
	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.EspesorMM, &s.Color, &s.PrecioML,
		&s.Activo, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("error getting separador by id: %w", err)
	}

	return &s, nil
}

// Pulidos
func (r *SupabasePrecioRepository) GetPulidos(ctx context.Context) ([]*entities.PrecioPulido, error) {
	query := `
		SELECT id, tipo_pulido, precio_ml, activo, created_at, updated_at
		FROM precios_pulidos
		WHERE activo = TRUE
		ORDER BY tipo_pulido
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error querying pulidos: %w", err)
	}
	defer rows.Close()

	// Inicializar como slice vacío en lugar de nil para que JSON devuelva [] en lugar de null
	pulidos := make([]*entities.PrecioPulido, 0)
	for rows.Next() {
		var p entities.PrecioPulido
		if err := rows.Scan(
			&p.ID, &p.TipoPulido, &p.PrecioML,
			&p.Activo, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("error scanning pulido: %w", err)
		}
		pulidos = append(pulidos, &p)
	}

	return pulidos, nil
}

func (r *SupabasePrecioRepository) GetPulidoByID(ctx context.Context, id uuid.UUID) (*entities.PrecioPulido, error) {
	query := `
		SELECT id, tipo_pulido, precio_ml, activo, created_at, updated_at
		FROM precios_pulidos
		WHERE id = $1
	`

	var p entities.PrecioPulido
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.TipoPulido, &p.PrecioML,
		&p.Activo, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("error getting pulido by id: %w", err)
	}

	return &p, nil
}

// Sellos
func (r *SupabasePrecioRepository) GetSellos(ctx context.Context) ([]*entities.PrecioSello, error) {
	query := `
		SELECT id, tipo_sello, subtipo, precio_ml, activo, created_at, updated_at
		FROM precios_sellos
		WHERE activo = TRUE
		ORDER BY tipo_sello, subtipo
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error querying sellos: %w", err)
	}
	defer rows.Close()

	// Inicializar como slice vacío en lugar de nil para que JSON devuelva [] en lugar de null
	sellos := make([]*entities.PrecioSello, 0)
	for rows.Next() {
		var s entities.PrecioSello
		if err := rows.Scan(
			&s.ID, &s.TipoSello, &s.Subtipo, &s.PrecioML,
			&s.Activo, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("error scanning sello: %w", err)
		}
		sellos = append(sellos, &s)
	}

	return sellos, nil
}

func (r *SupabasePrecioRepository) GetSelloByID(ctx context.Context, id uuid.UUID) (*entities.PrecioSello, error) {
	query := `
		SELECT id, tipo_sello, subtipo, precio_ml, activo, created_at, updated_at
		FROM precios_sellos
		WHERE id = $1
	`

	var s entities.PrecioSello
	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.TipoSello, &s.Subtipo, &s.PrecioML,
		&s.Activo, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("error getting sello by id: %w", err)
	}

	return &s, nil
}
