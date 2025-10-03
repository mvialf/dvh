package supabase

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"github.com/mvial/dvhpro-backend/internal/domain/entities"
	"github.com/mvial/dvhpro-backend/internal/domain/valueobjects"
	"github.com/mvial/dvhpro-backend/internal/ports/repositories"
	"github.com/mvial/dvhpro-backend/pkg/money"
)

type SupabaseCotizacionRepository struct {
	db *pgxpool.Pool
}

func NewSupabaseCotizacionRepository(db *pgxpool.Pool) repositories.CotizacionRepository {
	return &SupabaseCotizacionRepository{db: db}
}

func (r *SupabaseCotizacionRepository) Create(ctx context.Context, cotizacion *entities.Cotizacion) error {
	query := `
		INSERT INTO cotizaciones (
			id, cliente_id,
			ancho_mm, altura_mm, area_m2, perimetro_ml,
			vidrio_1_id, vidrio_2_id, separador_id, pulido_id, sello_primario_id, sello_secundario_id,
			vidrio_1_precio, vidrio_2_precio, separador_precio, pulido_precio, sello_primario_precio, sello_secundario_precio,
			costo_total, estado, notas, created_at, updated_at
		) VALUES (
			$1, $2,
			$3, $4, $5, $6,
			$7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17, $18,
			$19, $20, $21, $22, $23
		) RETURNING numero_cotizacion
	`

	err := r.db.QueryRow(ctx, query,
		cotizacion.ID,
		cotizacion.ClienteID,
		cotizacion.Dimensiones.AnchoMM,
		cotizacion.Dimensiones.AltoMM,
		cotizacion.Dimensiones.AreaM2,
		cotizacion.Dimensiones.PerimetroML,
		cotizacion.Materiales.Vidrio1.ID,
		cotizacion.Materiales.Vidrio2.ID,
		cotizacion.Materiales.Separador.ID,
		cotizacion.Materiales.Pulido.ID,
		cotizacion.Materiales.SelloPrimario.ID,
		cotizacion.Materiales.SelloSecundario.ID,
		cotizacion.Materiales.Vidrio1.Precio,
		cotizacion.Materiales.Vidrio2.Precio,
		cotizacion.Materiales.Separador.Precio,
		cotizacion.Materiales.Pulido.Precio,
		cotizacion.Materiales.SelloPrimario.Precio,
		cotizacion.Materiales.SelloSecundario.Precio,
		cotizacion.ResumenCostos.Total,
		cotizacion.Estado,
		nullableString(cotizacion.Notas),
		cotizacion.CreatedAt,
		cotizacion.UpdatedAt,
	).Scan(&cotizacion.NumeroCotizacion)

	if err != nil {
		return fmt.Errorf("error creating cotizacion: %w", err)
	}

	return nil
}

func (r *SupabaseCotizacionRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Cotizacion, error) {
	query := `
		SELECT
			id, numero_cotizacion, cliente_id,
			ancho_mm, altura_mm, area_m2, perimetro_ml,
			vidrio_1_id, vidrio_2_id, separador_id, pulido_id, sello_primario_id, sello_secundario_id,
			vidrio_1_precio, vidrio_2_precio, separador_precio, pulido_precio, sello_primario_precio, sello_secundario_precio,
			costo_total, estado, notas, created_at, updated_at
		FROM cotizaciones
		WHERE id = $1
	`

	var (
		c                entities.Cotizacion
		anchoMM          int
		altoMM           int
		areaM2           decimal.Decimal
		perimetroML      decimal.Decimal
		vidrio1ID        uuid.UUID
		vidrio2ID        uuid.UUID
		separadorID      uuid.UUID
		pulidoID         uuid.UUID
		selloPrimarioID  uuid.UUID
		selloSecundID    uuid.UUID
		vidrio1Precio    money.Money
		vidrio2Precio    money.Money
		separadorPrecio  money.Money
		pulidoPrecio     money.Money
		selloPrimPrecio  money.Money
		selloSecPrecio   money.Money
		costoTotal       money.Money
		notas            sql.NullString
	)

	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID,
		&c.NumeroCotizacion,
		&c.ClienteID,
		&anchoMM,
		&altoMM,
		&areaM2,
		&perimetroML,
		&vidrio1ID,
		&vidrio2ID,
		&separadorID,
		&pulidoID,
		&selloPrimarioID,
		&selloSecundID,
		&vidrio1Precio,
		&vidrio2Precio,
		&separadorPrecio,
		&pulidoPrecio,
		&selloPrimPrecio,
		&selloSecPrecio,
		&costoTotal,
		&c.Estado,
		&notas,
		&c.CreatedAt,
		&c.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("error getting cotizacion by id: %w", err)
	}

	// Reconstruir value objects
	c.Dimensiones = valueobjects.NewDimensiones(anchoMM, altoMM, areaM2, perimetroML)

	c.Materiales = valueobjects.Materiales{
		Vidrio1:         valueobjects.MaterialSeleccionado{ID: vidrio1ID, Precio: vidrio1Precio},
		Vidrio2:         valueobjects.MaterialSeleccionado{ID: vidrio2ID, Precio: vidrio2Precio},
		Separador:       valueobjects.MaterialSeleccionado{ID: separadorID, Precio: separadorPrecio},
		Pulido:          valueobjects.MaterialSeleccionado{ID: pulidoID, Precio: pulidoPrecio},
		SelloPrimario:   valueobjects.MaterialSeleccionado{ID: selloPrimarioID, Precio: selloPrimPrecio},
		SelloSecundario: valueobjects.MaterialSeleccionado{ID: selloSecundID, Precio: selloSecPrecio},
	}

	c.ResumenCostos = valueobjects.ResumenCostos{
		Total: costoTotal,
	}

	if notas.Valid {
		c.Notas = notas.String
	}

	return &c, nil
}

func (r *SupabaseCotizacionRepository) List(ctx context.Context, filters repositories.CotizacionFilters) ([]*entities.Cotizacion, int, error) {
	queryBuilder := strings.Builder{}
	queryBuilder.WriteString(`
		SELECT
			id, numero_cotizacion, cliente_id,
			ancho_mm, altura_mm, area_m2, perimetro_ml,
			vidrio_1_id, vidrio_2_id, separador_id, pulido_id, sello_primario_id, sello_secundario_id,
			vidrio_1_precio, vidrio_2_precio, separador_precio, pulido_precio, sello_primario_precio, sello_secundario_precio,
			costo_total, estado, notas, created_at, updated_at
		FROM cotizaciones
	`)

	var args []interface{}
	argIndex := 1
	whereAdded := false

	if filters.ClienteID != nil {
		queryBuilder.WriteString(fmt.Sprintf(" WHERE cliente_id = $%d", argIndex))
		args = append(args, *filters.ClienteID)
		argIndex++
		whereAdded = true
	}

	if filters.Estado != nil {
		if whereAdded {
			queryBuilder.WriteString(" AND")
		} else {
			queryBuilder.WriteString(" WHERE")
		}
		queryBuilder.WriteString(fmt.Sprintf(" estado = $%d", argIndex))
		args = append(args, *filters.Estado)
		argIndex++
	}

	queryBuilder.WriteString(" ORDER BY created_at DESC")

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

	rows, err := r.db.Query(ctx, queryBuilder.String(), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("error listing cotizaciones: %w", err)
	}
	defer rows.Close()

	// Inicializar como slice vacío en lugar de nil para que JSON devuelva [] en lugar de null
	cotizaciones := make([]*entities.Cotizacion, 0)
	for rows.Next() {
		var (
			c                entities.Cotizacion
			anchoMM          int
			altoMM           int
			areaM2           decimal.Decimal
			perimetroML      decimal.Decimal
			vidrio1ID        uuid.UUID
			vidrio2ID        uuid.UUID
			separadorID      uuid.UUID
			pulidoID         uuid.UUID
			selloPrimarioID  uuid.UUID
			selloSecundID    uuid.UUID
			vidrio1Precio    money.Money
			vidrio2Precio    money.Money
			separadorPrecio  money.Money
			pulidoPrecio     money.Money
			selloPrimPrecio  money.Money
			selloSecPrecio   money.Money
			costoTotal       money.Money
			notas            sql.NullString
		)

		if err := rows.Scan(
			&c.ID,
			&c.NumeroCotizacion,
			&c.ClienteID,
			&anchoMM,
			&altoMM,
			&areaM2,
			&perimetroML,
			&vidrio1ID,
			&vidrio2ID,
			&separadorID,
			&pulidoID,
			&selloPrimarioID,
			&selloSecundID,
			&vidrio1Precio,
			&vidrio2Precio,
			&separadorPrecio,
			&pulidoPrecio,
			&selloPrimPrecio,
			&selloSecPrecio,
			&costoTotal,
			&c.Estado,
			&notas,
			&c.CreatedAt,
			&c.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("error scanning cotizacion: %w", err)
		}

		c.Dimensiones = valueobjects.NewDimensiones(anchoMM, altoMM, areaM2, perimetroML)
		c.Materiales = valueobjects.Materiales{
			Vidrio1:         valueobjects.MaterialSeleccionado{ID: vidrio1ID, Precio: vidrio1Precio},
			Vidrio2:         valueobjects.MaterialSeleccionado{ID: vidrio2ID, Precio: vidrio2Precio},
			Separador:       valueobjects.MaterialSeleccionado{ID: separadorID, Precio: separadorPrecio},
			Pulido:          valueobjects.MaterialSeleccionado{ID: pulidoID, Precio: pulidoPrecio},
			SelloPrimario:   valueobjects.MaterialSeleccionado{ID: selloPrimarioID, Precio: selloPrimPrecio},
			SelloSecundario: valueobjects.MaterialSeleccionado{ID: selloSecundID, Precio: selloSecPrecio},
		}
		c.ResumenCostos = valueobjects.ResumenCostos{Total: costoTotal}
		if notas.Valid {
			c.Notas = notas.String
		}

		cotizaciones = append(cotizaciones, &c)
	}

	// Contar total
	countQuery := "SELECT COUNT(*) FROM cotizaciones"
	var countArgs []interface{}
	countArgIndex := 1
	whereAdded = false

	if filters.ClienteID != nil {
		countQuery += fmt.Sprintf(" WHERE cliente_id = $%d", countArgIndex)
		countArgs = append(countArgs, *filters.ClienteID)
		countArgIndex++
		whereAdded = true
	}

	if filters.Estado != nil {
		if whereAdded {
			countQuery += " AND"
		} else {
			countQuery += " WHERE"
		}
		countQuery += fmt.Sprintf(" estado = $%d", countArgIndex)
		countArgs = append(countArgs, *filters.Estado)
	}

	var total int
	err = r.db.QueryRow(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("error counting cotizaciones: %w", err)
	}

	return cotizaciones, total, nil
}

func (r *SupabaseCotizacionRepository) Update(ctx context.Context, cotizacion *entities.Cotizacion) error {
	query := `
		UPDATE cotizaciones
		SET estado = $2, notas = $3, updated_at = $4
		WHERE id = $1
	`

	_, err := r.db.Exec(ctx, query,
		cotizacion.ID,
		cotizacion.Estado,
		nullableString(cotizacion.Notas),
		cotizacion.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("error updating cotizacion: %w", err)
	}

	return nil
}

func nullableString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}
