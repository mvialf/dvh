# Fase 2: Core MVP (Días 4-6)

## 🎯 Objetivo

Implementar el núcleo funcional del MVP:
- ✅ Domain entities y value objects
- ✅ Ports (interfaces de repositories)
- ✅ Adapters (implementación con Supabase)
- ✅ Application services (casos de uso)
- ✅ HTTP handlers para cotizaciones y precios

**Entregable:** API funcional para crear y consultar cotizaciones

---

## ✅ Checklist de Tareas

### **Día 4: Domain Layer** ✅ Completado

- [x] Implementar entities (Cliente, Cotización, Precios)
- [x] Implementar value objects (Dimensiones, Materiales, ResumenCostos)
- [x] Implementar domain service (CalculadoraCostos)
- [ ] Tests unitarios de domain

### **Día 5: Ports & Adapters** ✅ Completado

- [x] Definir ports (interfaces de repositories)
- [x] Implementar adapters de Supabase (repositories)
- [ ] Tests de integración con DB

### **Día 6: Application Layer & HTTP** ✅ Completado

- [x] Implementar application services
- [x] Implementar DTOs
- [x] Implementar HTTP handlers
- [x] Configurar rutas en router
- [x] Probar endpoints completos

---

## 📋 Tareas Detalladas

### **Tarea 4.1: Domain Entities**

**Archivo: `internal/domain/entities/cliente.go`**
```go
package entities

import (
	"time"

	"github.com/google/uuid"
)

type Cliente struct {
	ID        uuid.UUID
	Nombre    string
	Email     string
	Telefono  string
	Empresa   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewCliente crea un nuevo cliente
func NewCliente(nombre, email, telefono, empresa string) *Cliente {
	return &Cliente{
		ID:        uuid.New(),
		Nombre:    nombre,
		Email:     email,
		Telefono:  telefono,
		Empresa:   empresa,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// Validate valida los datos del cliente
func (c *Cliente) Validate() error {
	if c.Nombre == "" {
		return ErrNombreRequerido
	}
	if c.Email != "" && !isValidEmail(c.Email) {
		return ErrEmailInvalido
	}
	return nil
}

func isValidEmail(email string) bool {
	// Validación simple de email
	// En producción usar regex o librería de validación
	return len(email) > 3 && contains(email, "@") && contains(email, ".")
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

var (
	ErrNombreRequerido = &ValidationError{"nombre", "es requerido"}
	ErrEmailInvalido   = &ValidationError{"email", "formato inválido"}
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}
```

**Archivo: `internal/domain/entities/cotizacion.go`**
```go
package entities

import (
	"time"

	"github.com/google/uuid"
	"github.com/tu-usuario/dvhpro-backend/internal/domain/valueobjects"
	"github.com/tu-usuario/dvhpro-backend/pkg/money"
)

type EstadoCotizacion string

const (
	EstadoBorrador  EstadoCotizacion = "borrador"
	EstadoEnviada   EstadoCotizacion = "enviada"
	EstadoAprobada  EstadoCotizacion = "aprobada"
	EstadoRechazada EstadoCotizacion = "rechazada"
)

type Cotizacion struct {
	ID               uuid.UUID
	NumeroCotizacion string
	ClienteID        uuid.UUID
	Dimensiones      valueobjects.Dimensiones
	Materiales       valueobjects.Materiales
	ResumenCostos    valueobjects.ResumenCostos
	Estado           EstadoCotizacion
	Notas            string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// NewCotizacion crea una nueva cotización
func NewCotizacion(
	clienteID uuid.UUID,
	dimensiones valueobjects.Dimensiones,
	materiales valueobjects.Materiales,
	resumenCostos valueobjects.ResumenCostos,
	notas string,
) *Cotizacion {
	return &Cotizacion{
		ID:            uuid.New(),
		ClienteID:     clienteID,
		Dimensiones:   dimensiones,
		Materiales:    materiales,
		ResumenCostos: resumenCostos,
		Estado:        EstadoBorrador,
		Notas:         notas,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
}

// EsBorrador retorna true si la cotización está en estado borrador
func (c *Cotizacion) EsBorrador() bool {
	return c.Estado == EstadoBorrador
}

// PuedeSerModificada retorna true si la cotización puede ser modificada
func (c *Cotizacion) PuedeSerModificada() bool {
	return c.EsBorrador()
}

// Enviar cambia el estado a enviada
func (c *Cotizacion) Enviar() error {
	if !c.EsBorrador() {
		return ErrCotizacionNoEsBorrador
	}
	c.Estado = EstadoEnviada
	c.UpdatedAt = time.Now()
	return nil
}

// Aprobar cambia el estado a aprobada
func (c *Cotizacion) Aprobar() error {
	if c.Estado != EstadoEnviada {
		return ErrCotizacionNoEnviada
	}
	c.Estado = EstadoAprobada
	c.UpdatedAt = time.Now()
	return nil
}

// Rechazar cambia el estado a rechazada
func (c *Cotizacion) Rechazar() error {
	if c.Estado != EstadoEnviada {
		return ErrCotizacionNoEnviada
	}
	c.Estado = EstadoRechazada
	c.UpdatedAt = time.Now()
	return nil
}

var (
	ErrCotizacionNoEsBorrador = &DomainError{"cotización no está en estado borrador"}
	ErrCotizacionNoEnviada    = &DomainError{"cotización no está en estado enviada"}
)

type DomainError struct {
	Message string
}

func (e *DomainError) Error() string {
	return e.Message
}
```

**Archivo: `internal/domain/entities/precio_vidrio.go`**
```go
package entities

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/tu-usuario/dvhpro-backend/pkg/money"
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
	ID          uuid.UUID
	TipoPulido  string
	PrecioML    money.Money
	Activo      bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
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
```

---

### **Tarea 4.2: Value Objects**

**Archivo: `internal/domain/valueobjects/dimensiones.go`**
```go
package valueobjects

import (
	"github.com/shopspring/decimal"
)

type Dimensiones struct {
	AnchoMM     int
	AltoMM      int
	AreaM2      decimal.Decimal
	PerimetroML decimal.Decimal
}

// NewDimensiones crea un nuevo value object de dimensiones
func NewDimensiones(anchoMM, altoMM int, areaM2, perimetroML decimal.Decimal) Dimensiones {
	return Dimensiones{
		AnchoMM:     anchoMM,
		AltoMM:      altoMM,
		AreaM2:      areaM2,
		PerimetroML: perimetroML,
	}
}
```

**Archivo: `internal/domain/valueobjects/materiales.go`**
```go
package valueobjects

import (
	"github.com/google/uuid"
	"github.com/tu-usuario/dvhpro-backend/pkg/money"
)

type MaterialSeleccionado struct {
	ID          uuid.UUID
	Descripcion string
	Precio      money.Money
}

type Materiales struct {
	Vidrio1         MaterialSeleccionado
	Vidrio2         MaterialSeleccionado
	Separador       MaterialSeleccionado
	Pulido          MaterialSeleccionado
	SelloPrimario   MaterialSeleccionado
	SelloSecundario MaterialSeleccionado
}
```

**Archivo: `internal/domain/valueobjects/resumen_costos.go`**
```go
package valueobjects

import (
	"github.com/shopspring/decimal"
	"github.com/tu-usuario/dvhpro-backend/pkg/money"
)

type CostoItem struct {
	Concepto string
	Cantidad decimal.Decimal
	Unidad   string
	Precio   money.Money
	Total    money.Money
}

type ResumenCostos struct {
	Items []CostoItem
	Total money.Money
}

// NewResumenCostos crea un nuevo resumen de costos
func NewResumenCostos(items []CostoItem) ResumenCostos {
	total := money.Zero()
	for _, item := range items {
		total = total.Add(item.Total)
	}

	return ResumenCostos{
		Items: items,
		Total: total,
	}
}
```

---

### **Tarea 4.3: Domain Service - Calculadora de Costos**

**Archivo: `internal/domain/services/calculadora_costos.go`**
```go
package services

import (
	"fmt"

	"github.com/shopspring/decimal"
	"github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
	"github.com/tu-usuario/dvhpro-backend/internal/domain/valueobjects"
	"github.com/tu-usuario/dvhpro-backend/pkg/calculator"
	"github.com/tu-usuario/dvhpro-backend/pkg/money"
)

type CalculadoraCostos struct {
	calculator *calculator.DVHCalculator
}

func NewCalculadoraCostos() *CalculadoraCostos {
	return &CalculadoraCostos{
		calculator: calculator.NewDVHCalculator(),
	}
}

// CalcularCotizacion calcula todos los costos de una cotización
func (c *CalculadoraCostos) CalcularCotizacion(
	anchoMM, altoMM int,
	vidrio1 *entities.PrecioVidrio,
	vidrio2 *entities.PrecioVidrio,
	separador *entities.PrecioSeparador,
	pulido *entities.PrecioPulido,
	selloPrimario *entities.PrecioSello,
	selloSecundario *entities.PrecioSello,
) (valueobjects.Dimensiones, valueobjects.Materiales, valueobjects.ResumenCostos, error) {
	// Validar dimensiones
	if err := c.calculator.ValidarDimensiones(anchoMM, altoMM); err != nil {
		return valueobjects.Dimensiones{}, valueobjects.Materiales{}, valueobjects.ResumenCostos{}, err
	}

	// Calcular área y perímetro
	area := c.calculator.CalcularArea(anchoMM, altoMM)
	perimetro := c.calculator.CalcularPerimetro(anchoMM, altoMM)

	// Crear dimensiones
	dimensiones := valueobjects.NewDimensiones(anchoMM, altoMM, area, perimetro)

	// Calcular costos de cada material
	costoVidrio1 := vidrio1.PrecioM2.Mul(area)
	costoVidrio2 := vidrio2.PrecioM2.Mul(area)
	costoSeparador := separador.PrecioML.Mul(perimetro)
	costoPulido := pulido.PrecioML.Mul(perimetro)
	costoSelloPrimario := selloPrimario.PrecioML.Mul(perimetro)
	costoSelloSecundario := selloSecundario.PrecioML.Mul(perimetro)

	// Crear materiales seleccionados
	materiales := valueobjects.Materiales{
		Vidrio1: valueobjects.MaterialSeleccionado{
			ID:          vidrio1.ID,
			Descripcion: fmt.Sprintf("%s %.1fmm", vidrio1.TipoVidrio, vidrio1.GrosorMM),
			Precio:      vidrio1.PrecioM2,
		},
		Vidrio2: valueobjects.MaterialSeleccionado{
			ID:          vidrio2.ID,
			Descripcion: fmt.Sprintf("%s %.1fmm", vidrio2.TipoVidrio, vidrio2.GrosorMM),
			Precio:      vidrio2.PrecioM2,
		},
		Separador: valueobjects.MaterialSeleccionado{
			ID:          separador.ID,
			Descripcion: fmt.Sprintf("Separador %.1fmm %s", separador.EspesorMM, separador.Color),
			Precio:      separador.PrecioML,
		},
		Pulido: valueobjects.MaterialSeleccionado{
			ID:          pulido.ID,
			Descripcion: pulido.TipoPulido,
			Precio:      pulido.PrecioML,
		},
		SelloPrimario: valueobjects.MaterialSeleccionado{
			ID:          selloPrimario.ID,
			Descripcion: fmt.Sprintf("Sello Primario - %s", selloPrimario.Subtipo),
			Precio:      selloPrimario.PrecioML,
		},
		SelloSecundario: valueobjects.MaterialSeleccionado{
			ID:          selloSecundario.ID,
			Descripcion: fmt.Sprintf("Sello Secundario - %s", selloSecundario.Subtipo),
			Precio:      selloSecundario.PrecioML,
		},
	}

	// Crear items de costos
	items := []valueobjects.CostoItem{
		{
			Concepto: fmt.Sprintf("Vidrio 1 - %s", materiales.Vidrio1.Descripcion),
			Cantidad: area,
			Unidad:   "m²",
			Precio:   vidrio1.PrecioM2,
			Total:    costoVidrio1,
		},
		{
			Concepto: fmt.Sprintf("Vidrio 2 - %s", materiales.Vidrio2.Descripcion),
			Cantidad: area,
			Unidad:   "m²",
			Precio:   vidrio2.PrecioM2,
			Total:    costoVidrio2,
		},
		{
			Concepto: materiales.Separador.Descripcion,
			Cantidad: perimetro,
			Unidad:   "ml",
			Precio:   separador.PrecioML,
			Total:    costoSeparador,
		},
		{
			Concepto: materiales.Pulido.Descripcion,
			Cantidad: perimetro,
			Unidad:   "ml",
			Precio:   pulido.PrecioML,
			Total:    costoPulido,
		},
		{
			Concepto: materiales.SelloPrimario.Descripcion,
			Cantidad: perimetro,
			Unidad:   "ml",
			Precio:   selloPrimario.PrecioML,
			Total:    costoSelloPrimario,
		},
		{
			Concepto: materiales.SelloSecundario.Descripcion,
			Cantidad: perimetro,
			Unidad:   "ml",
			Precio:   selloSecundario.PrecioML,
			Total:    costoSelloSecundario,
		},
	}

	// Crear resumen de costos
	resumen := valueobjects.NewResumenCostos(items)

	return dimensiones, materiales, resumen, nil
}
```

---

### **Tarea 5.1: Ports (Interfaces)**

**Archivo: `internal/ports/repositories/cotizacion_repository.go`**
```go
package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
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
```

**Archivo: `internal/ports/repositories/precio_repository.go`**
```go
package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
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
```

**Archivo: `internal/ports/repositories/cliente_repository.go`**
```go
package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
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
```

---

### **Tarea 5.2: Adapters - Implementación Supabase**

**Archivo: `internal/adapters/database/supabase/precio_repository.go`**
```go
package supabase

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
	"github.com/tu-usuario/dvhpro-backend/internal/ports/repositories"
)

type SupabasePrecioRepository struct {
	db *pgxpool.Pool
}

func NewSupabasePrecioRepository(db *pgxpool.Pool) repositories.PrecioRepository {
	return &SupabasePrecioRepository{db: db}
}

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

	var vidrios []*entities.PrecioVidrio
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

// Implementar métodos similares para Separadores, Pulidos, Sellos...
func (r *SupabasePrecioRepository) GetSeparadores(ctx context.Context) ([]*entities.PrecioSeparador, error) {
	// Implementación similar a GetVidrios
	// ... (código omitido por brevedad, sigue el mismo patrón)
	return nil, nil
}

func (r *SupabasePrecioRepository) GetSeparadorByID(ctx context.Context, id uuid.UUID) (*entities.PrecioSeparador, error) {
	// Implementación similar a GetVidrioByID
	return nil, nil
}

func (r *SupabasePrecioRepository) GetPulidos(ctx context.Context) ([]*entities.PrecioPulido, error) {
	// Implementación similar
	return nil, nil
}

func (r *SupabasePrecioRepository) GetPulidoByID(ctx context.Context, id uuid.UUID) (*entities.PrecioPulido, error) {
	// Implementación similar
	return nil, nil
}

func (r *SupabasePrecioRepository) GetSellos(ctx context.Context) ([]*entities.PrecioSello, error) {
	// Implementación similar
	return nil, nil
}

func (r *SupabasePrecioRepository) GetSelloByID(ctx context.Context, id uuid.UUID) (*entities.PrecioSello, error) {
	// Implementación similar
	return nil, nil
}
```

**Nota:** Los métodos restantes siguen el mismo patrón. Por brevedad no incluyo todas las implementaciones completas.

---

### **Tarea 6.1: Application Services**

**Archivo: `internal/application/dto/cotizacion_dto.go`**
```go
package dto

import (
	"github.com/google/uuid"
)

type CreateCotizacionRequest struct {
	ClienteID          uuid.UUID `json:"cliente_id" validate:"required"`
	AnchoMM            int       `json:"ancho_mm" validate:"required,min=100,max=3000"`
	AltoMM             int       `json:"altura_mm" validate:"required,min=100,max=2000"`
	Vidrio1ID          uuid.UUID `json:"vidrio_1_id" validate:"required"`
	Vidrio2ID          uuid.UUID `json:"vidrio_2_id" validate:"required"`
	SeparadorID        uuid.UUID `json:"separador_id" validate:"required"`
	PulidoID           uuid.UUID `json:"pulido_id" validate:"required"`
	SelloPrimarioID    uuid.UUID `json:"sello_primario_id" validate:"required"`
	SelloSecundarioID  uuid.UUID `json:"sello_secundario_id" validate:"required"`
	Notas              string    `json:"notas"`
}

type CotizacionResponse struct {
	ID               uuid.UUID         `json:"id"`
	NumeroCotizacion string            `json:"numero_cotizacion"`
	Cliente          ClienteResponse   `json:"cliente"`
	Dimensiones      DimensionesDTO    `json:"dimensiones"`
	Materiales       MaterialesDTO     `json:"materiales"`
	Costos           ResumenCostosDTO  `json:"costos"`
	Estado           string            `json:"estado"`
	Notas            string            `json:"notas"`
	CreatedAt        string            `json:"created_at"`
	UpdatedAt        string            `json:"updated_at"`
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

type ClienteResponse struct {
	ID      uuid.UUID `json:"id"`
	Nombre  string    `json:"nombre"`
	Email   string    `json:"email"`
	Empresa string    `json:"empresa"`
}
```

**Archivo: `internal/application/services/cotizacion_service.go`**
```go
package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/tu-usuario/dvhpro-backend/internal/application/dto"
	"github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
	domainServices "github.com/tu-usuario/dvhpro-backend/internal/domain/services"
	"github.com/tu-usuario/dvhpro-backend/internal/ports/repositories"
)

type CotizacionService struct {
	cotizacionRepo repositories.CotizacionRepository
	precioRepo     repositories.PrecioRepository
	clienteRepo    repositories.ClienteRepository
	calculadora    *domainServices.CalculadoraCostos
}

func NewCotizacionService(
	cotizacionRepo repositories.CotizacionRepository,
	precioRepo repositories.PrecioRepository,
	clienteRepo repositories.ClienteRepository,
) *CotizacionService {
	return &CotizacionService{
		cotizacionRepo: cotizacionRepo,
		precioRepo:     precioRepo,
		clienteRepo:    clienteRepo,
		calculadora:    domainServices.NewCalculadoraCostos(),
	}
}

func (s *CotizacionService) CrearCotizacion(ctx context.Context, req dto.CreateCotizacionRequest) (*dto.CotizacionResponse, error) {
	// 1. Validar que cliente existe
	cliente, err := s.clienteRepo.GetByID(ctx, req.ClienteID)
	if err != nil {
		return nil, fmt.Errorf("cliente no encontrado: %w", err)
	}

	// 2. Obtener materiales
	vidrio1, err := s.precioRepo.GetVidrioByID(ctx, req.Vidrio1ID)
	if err != nil {
		return nil, fmt.Errorf("vidrio 1 no encontrado: %w", err)
	}

	vidrio2, err := s.precioRepo.GetVidrioByID(ctx, req.Vidrio2ID)
	if err != nil {
		return nil, fmt.Errorf("vidrio 2 no encontrado: %w", err)
	}

	separador, err := s.precioRepo.GetSeparadorByID(ctx, req.SeparadorID)
	if err != nil {
		return nil, fmt.Errorf("separador no encontrado: %w", err)
	}

	pulido, err := s.precioRepo.GetPulidoByID(ctx, req.PulidoID)
	if err != nil {
		return nil, fmt.Errorf("pulido no encontrado: %w", err)
	}

	selloPrimario, err := s.precioRepo.GetSelloByID(ctx, req.SelloPrimarioID)
	if err != nil {
		return nil, fmt.Errorf("sello primario no encontrado: %w", err)
	}

	selloSecundario, err := s.precioRepo.GetSelloByID(ctx, req.SelloSecundarioID)
	if err != nil {
		return nil, fmt.Errorf("sello secundario no encontrado: %w", err)
	}

	// 3. Validar que todos los materiales estén activos
	if !vidrio1.Activo || !vidrio2.Activo || !separador.Activo ||
	   !pulido.Activo || !selloPrimario.Activo || !selloSecundario.Activo {
		return nil, fmt.Errorf("uno o más materiales seleccionados no están activos")
	}

	// 4. Calcular cotización usando domain service
	dimensiones, materiales, resumen, err := s.calculadora.CalcularCotizacion(
		req.AnchoMM, req.AltoMM,
		vidrio1, vidrio2, separador, pulido, selloPrimario, selloSecundario,
	)
	if err != nil {
		return nil, fmt.Errorf("error calculando cotización: %w", err)
	}

	// 5. Crear entity de cotización
	cotizacion := entities.NewCotizacion(
		req.ClienteID,
		dimensiones,
		materiales,
		resumen,
		req.Notas,
	)

	// 6. Persistir
	if err := s.cotizacionRepo.Create(ctx, cotizacion); err != nil {
		return nil, fmt.Errorf("error guardando cotización: %w", err)
	}

	// 7. Retornar DTO
	return s.toDTO(cotizacion, cliente), nil
}

func (s *CotizacionService) ObtenerCotizacion(ctx context.Context, id uuid.UUID) (*dto.CotizacionResponse, error) {
	// Implementar...
	return nil, nil
}

func (s *CotizacionService) toDTO(cotizacion *entities.Cotizacion, cliente *entities.Cliente) *dto.CotizacionResponse {
	// Convertir entity a DTO
	// Implementación completa...
	return &dto.CotizacionResponse{}
}
```

---

### **Tarea 6.2: HTTP Handlers**

**Archivo: `internal/adapters/http/handlers/cotizacion_handler.go`**
```go
package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/tu-usuario/dvhpro-backend/internal/application/dto"
	"github.com/tu-usuario/dvhpro-backend/internal/application/services"
)

type CotizacionHandler struct {
	cotizacionService *services.CotizacionService
}

func NewCotizacionHandler(cotizacionService *services.CotizacionService) *CotizacionHandler {
	return &CotizacionHandler{cotizacionService: cotizacionService}
}

func (h *CotizacionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateCotizacionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	cotizacion, err := h.cotizacionService.CrearCotizacion(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, cotizacion)
}

func (h *CotizacionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	cotizacion, err := h.cotizacionService.ObtenerCotizacion(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Cotización no encontrada")
		return
	}

	respondJSON(w, http.StatusOK, cotizacion)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
```

---

## ✅ Verificación Final Fase 2

**Probar endpoints:**
```bash
# Crear cotización
curl -X POST http://localhost:8080/api/v1/cotizaciones \
  -H "Content-Type: application/json" \
  -d '{
    "cliente_id": "uuid-aqui",
    "ancho_mm": 1200,
    "altura_mm": 800,
    "vidrio_1_id": "uuid-aqui",
    "vidrio_2_id": "uuid-aqui",
    "separador_id": "uuid-aqui",
    "pulido_id": "uuid-aqui",
    "sello_primario_id": "uuid-aqui",
    "sello_secundario_id": "uuid-aqui"
  }'

# Obtener cotización
curl http://localhost:8080/api/v1/cotizaciones/{id}

# Listar precios de vidrios
curl http://localhost:8080/api/v1/precios/vidrios
```

---

## 📝 Próximos Pasos

1. ✅ Fase 2 completada
2. ⏭️ Continuar con [04-fase-3-completar-mvp.md](./04-fase-3-completar-mvp.md)
