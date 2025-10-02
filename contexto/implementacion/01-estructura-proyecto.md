# Estructura del Proyecto - Arquitectura Hexagonal

## 📂 Árbol Completo de Carpetas y Archivos

```
dvhpro-backend/
│
├── cmd/
│   └── api/
│       └── main.go                          # Entry point de la aplicación
│
├── internal/
│   │
│   ├── domain/                              # 🎯 DOMINIO (sin dependencias externas)
│   │   ├── entities/
│   │   │   ├── cliente.go                   # Entity Cliente
│   │   │   ├── cotizacion.go                # Entity Cotización
│   │   │   ├── precio_vidrio.go             # Entity PrecioVidrio
│   │   │   ├── precio_separador.go          # Entity PrecioSeparador
│   │   │   ├── precio_pulido.go             # Entity PrecioPulido
│   │   │   └── precio_sello.go              # Entity PrecioSello
│   │   │
│   │   ├── valueobjects/
│   │   │   ├── dimensiones.go               # VO Dimensiones (ancho, alto, área, perímetro)
│   │   │   ├── materiales.go                # VO Materiales seleccionados
│   │   │   ├── costo_item.go                # VO Item de costo
│   │   │   └── resumen_costos.go            # VO Resumen de costos
│   │   │
│   │   └── services/
│   │       └── calculadora_costos.go        # Domain Service para cálculo de costos
│   │
│   ├── ports/                               # 🔌 PORTS (interfaces/contratos)
│   │   │
│   │   ├── repositories/
│   │   │   ├── cotizacion_repository.go     # Interface CotizacionRepository
│   │   │   ├── cliente_repository.go        # Interface ClienteRepository
│   │   │   └── precio_repository.go         # Interface PrecioRepository
│   │   │
│   │   └── services/
│   │       ├── notifier.go                  # Interface para notificaciones (futuro)
│   │       └── pdf_generator.go             # Interface para generación PDF (futuro)
│   │
│   ├── adapters/                            # 🔩 ADAPTERS (implementaciones)
│   │   │
│   │   ├── database/
│   │   │   ├── supabase/
│   │   │   │   ├── connection.go            # Conexión a Supabase
│   │   │   │   ├── cotizacion_repository.go # Implementación con Supabase
│   │   │   │   ├── cliente_repository.go    # Implementación con Supabase
│   │   │   │   └── precio_repository.go     # Implementación con Supabase
│   │   │   │
│   │   │   └── postgres/                    # (Futuro) Implementación con Postgres nativo
│   │   │       └── README.md
│   │   │
│   │   ├── http/
│   │   │   ├── server.go                    # Configuración del servidor HTTP
│   │   │   ├── router.go                    # Configuración de rutas con Chi
│   │   │   ├── middleware/
│   │   │   │   ├── cors.go                  # Middleware CORS
│   │   │   │   ├── logger.go                # Middleware logging
│   │   │   │   └── recovery.go              # Middleware panic recovery
│   │   │   │
│   │   │   └── handlers/
│   │   │       ├── health_handler.go        # Handler health check
│   │   │       ├── cotizacion_handler.go    # Handlers de cotizaciones
│   │   │       ├── cliente_handler.go       # Handlers de clientes
│   │   │       └── precio_handler.go        # Handlers de precios
│   │   │
│   │   └── logger/
│   │       └── zerolog.go                   # Implementación de logger con zerolog
│   │
│   └── application/                         # 🎬 APPLICATION (casos de uso)
│       │
│       ├── services/
│       │   ├── cotizacion_service.go        # Casos de uso de cotizaciones
│       │   ├── cliente_service.go           # Casos de uso de clientes
│       │   └── precio_service.go            # Casos de uso de precios
│       │
│       └── dto/
│           ├── cotizacion_dto.go            # DTOs para requests/responses
│           ├── cliente_dto.go               # DTOs de clientes
│           └── error_dto.go                 # DTOs de errores
│
├── pkg/                                     # 📦 SHARED (reutilizable entre proyectos)
│   │
│   ├── money/
│   │   ├── money.go                         # Tipo Money con precisión decimal
│   │   └── money_test.go                    # Tests del tipo Money
│   │
│   ├── calculator/
│   │   ├── dvh_calculator.go                # Calculadora de DVH (área, perímetro)
│   │   └── dvh_calculator_test.go           # Tests de calculadora
│   │
│   └── validator/
│       └── dimensiones_validator.go         # Validador de dimensiones
│
├── config/
│   ├── config.go                            # Gestión de configuración
│   └── config.yaml                          # Configuración (opcional, si no usas solo .env)
│
├── migrations/
│   ├── 001_initial_schema.sql               # Schema inicial
│   ├── 002_seed_precios.sql                 # Datos iniciales de precios
│   └── README.md                            # Instrucciones de migración
│
├── tests/
│   ├── integration/
│   │   ├── cotizacion_test.go               # Tests de integración de cotizaciones
│   │   └── setup_test.go                    # Setup de tests
│   │
│   └── mocks/
│       ├── mock_cotizacion_repository.go    # Mocks generados
│       └── mock_precio_repository.go
│
├── scripts/
│   ├── dev.sh                               # Script para desarrollo local
│   ├── migrate.sh                           # Script para ejecutar migraciones
│   └── seed.sh                              # Script para cargar datos iniciales
│
├── .env.example                             # Ejemplo de variables de entorno
├── .gitignore
├── go.mod                                   # Dependencias
├── go.sum
├── Makefile                                 # Comandos útiles (make run, make test, etc.)
└── README.md                                # Documentación del proyecto
```

---

## 🏗️ Convenciones de Nombres

### **Packages:**
- `domain/entities` → Entidades del dominio (Cliente, Cotización)
- `domain/valueobjects` → Value Objects inmutables (Dimensiones, Money)
- `domain/services` → Servicios de dominio (lógica compleja que no pertenece a una entity)
- `ports` → Interfaces/contratos
- `adapters` → Implementaciones concretas
- `application/services` → Casos de uso (orquestan dominio + ports)

### **Archivos:**
- Entidades: `cliente.go`, `cotizacion.go` (singular)
- Repositories: `cotizacion_repository.go`
- Services: `cotizacion_service.go`
- Handlers: `cotizacion_handler.go`
- Tests: `*_test.go`

### **Structs:**
- Entidades: `Cliente`, `Cotizacion` (PascalCase)
- Interfaces: `CotizacionRepository`, `ClienteService` (PascalCase)
- DTOs: `CreateCotizacionRequest`, `CotizacionResponse` (PascalCase)

---

## 📦 Dependencias (go.mod)

```go
module github.com/tu-usuario/dvhpro-backend

go 1.22

require (
    // Router
    github.com/go-chi/chi/v5 v5.0.11

    // Database
    github.com/jackc/pgx/v5 v5.5.1
    github.com/jmoiron/sqlx v1.3.5

    // Decimal para Money
    github.com/shopspring/decimal v1.3.1

    // Configuración
    github.com/joho/godotenv v1.5.1
    github.com/spf13/viper v1.18.2

    // Validación
    github.com/go-playground/validator/v10 v10.16.0

    // Logging
    github.com/rs/zerolog v1.31.0

    // UUID
    github.com/google/uuid v1.5.0

    // Testing
    github.com/stretchr/testify v1.8.4
    github.com/golang/mock v1.6.0
)
```

---

## 🎯 Organización del Código

### **1. Domain (Núcleo del Negocio)**

**Reglas:**
- ❌ NO importa nada de `adapters`
- ❌ NO importa nada de `application`
- ✅ Solo lógica de negocio pura
- ✅ Sin dependencias de frameworks
- ✅ 100% testeable sin mocks

**Ejemplo:**
```go
// internal/domain/entities/cotizacion.go
package entities

import (
    "time"
    "github.com/google/uuid"
    "github.com/tu-usuario/dvhpro-backend/pkg/money"
)

type Cotizacion struct {
    ID               uuid.UUID
    NumeroCotizacion string
    ClienteID        uuid.UUID
    Dimensiones      Dimensiones
    Materiales       Materiales
    CostoTotal       money.Money
    Estado           EstadoCotizacion
    Notas            string
    CreatedAt        time.Time
    UpdatedAt        time.Time
}

// Método de negocio en la entity
func (c *Cotizacion) EsBorrador() bool {
    return c.Estado == EstadoBorrador
}

func (c *Cotizacion) PuedeSerModificada() bool {
    return c.EsBorrador()
}
```

---

### **2. Ports (Interfaces/Contratos)**

**Reglas:**
- ✅ Solo interfaces
- ✅ Define contratos del dominio
- ✅ Implementadas por adapters
- ❌ NO contiene lógica

**Ejemplo:**
```go
// internal/ports/repositories/cotizacion_repository.go
package repositories

import (
    "context"
    "github.com/google/uuid"
    "github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
)

type CotizacionRepository interface {
    Create(ctx context.Context, cotizacion *entities.Cotizacion) error
    GetByID(ctx context.Context, id uuid.UUID) (*entities.Cotizacion, error)
    List(ctx context.Context, filters CotizacionFilters) ([]*entities.Cotizacion, error)
    Update(ctx context.Context, cotizacion *entities.Cotizacion) error
    Delete(ctx context.Context, id uuid.UUID) error
}

type CotizacionFilters struct {
    ClienteID *uuid.UUID
    Estado    *string
    Limit     int
    Offset    int
}
```

---

### **3. Adapters (Implementaciones)**

**Reglas:**
- ✅ Implementa ports
- ✅ Contiene detalles de infraestructura
- ✅ Importa de `domain` y `ports`
- ❌ Dominio NO importa de adapters

**Ejemplo:**
```go
// internal/adapters/database/supabase/cotizacion_repository.go
package supabase

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
    "github.com/tu-usuario/dvhpro-backend/internal/ports/repositories"
)

type SupabaseCotizacionRepository struct {
    db *pgxpool.Pool
}

// Constructor
func NewSupabaseCotizacionRepository(db *pgxpool.Pool) repositories.CotizacionRepository {
    return &SupabaseCotizacionRepository{db: db}
}

// Implementación del port
func (r *SupabaseCotizacionRepository) Create(ctx context.Context, cotizacion *entities.Cotizacion) error {
    query := `INSERT INTO cotizaciones (...) VALUES (...)`
    _, err := r.db.Exec(ctx, query, ...)
    return err
}
```

---

### **4. Application Services (Casos de Uso)**

**Reglas:**
- ✅ Orquesta dominio + ports
- ✅ Coordina transacciones
- ✅ Maneja errores de aplicación
- ✅ Usa DTOs para entrada/salida
- ❌ NO contiene lógica de negocio (eso va en domain)

**Ejemplo:**
```go
// internal/application/services/cotizacion_service.go
package services

import (
    "context"
    "github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
    "github.com/tu-usuario/dvhpro-backend/internal/domain/services"
    "github.com/tu-usuario/dvhpro-backend/internal/ports/repositories"
    "github.com/tu-usuario/dvhpro-backend/internal/application/dto"
)

type CotizacionService struct {
    cotizacionRepo repositories.CotizacionRepository
    precioRepo     repositories.PrecioRepository
    clienteRepo    repositories.ClienteRepository
    calculadora    *services.CalculadoraCostos
}

func NewCotizacionService(
    cotizacionRepo repositories.CotizacionRepository,
    precioRepo repositories.PrecioRepository,
    clienteRepo repositories.ClienteRepository,
    calculadora *services.CalculadoraCostos,
) *CotizacionService {
    return &CotizacionService{
        cotizacionRepo: cotizacionRepo,
        precioRepo:     precioRepo,
        clienteRepo:    clienteRepo,
        calculadora:    calculadora,
    }
}

func (s *CotizacionService) CrearCotizacion(ctx context.Context, req dto.CreateCotizacionRequest) (*dto.CotizacionResponse, error) {
    // 1. Validar que cliente existe
    cliente, err := s.clienteRepo.GetByID(ctx, req.ClienteID)
    if err != nil {
        return nil, ErrClienteNoEncontrado
    }

    // 2. Obtener precios de materiales
    precios, err := s.obtenerPrecios(ctx, req)
    if err != nil {
        return nil, err
    }

    // 3. Usar domain service para calcular costos
    cotizacion := s.calculadora.CalcularCotizacion(req, precios)

    // 4. Persistir
    err = s.cotizacionRepo.Create(ctx, cotizacion)
    if err != nil {
        return nil, err
    }

    // 5. Retornar DTO
    return dto.FromCotizacion(cotizacion, cliente), nil
}
```

---

### **5. HTTP Handlers (Capa de Presentación)**

**Reglas:**
- ✅ Traduce HTTP a DTOs
- ✅ Llama a application services
- ✅ Maneja responses HTTP
- ❌ NO contiene lógica de negocio

**Ejemplo:**
```go
// internal/adapters/http/handlers/cotizacion_handler.go
package handlers

import (
    "encoding/json"
    "net/http"
    "github.com/go-chi/chi/v5"
    "github.com/tu-usuario/dvhpro-backend/internal/application/services"
    "github.com/tu-usuario/dvhpro-backend/internal/application/dto"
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
```

---

## 🧪 Testing

### **Estructura de Tests:**

```
tests/
├── unit/                    # Tests unitarios (domain puro)
│   └── domain/
│       └── calculadora_test.go
│
├── integration/             # Tests de integración (con DB real)
│   └── cotizacion_test.go
│
└── mocks/                   # Mocks generados
    └── mock_repositories.go
```

### **Ejemplo de Test Unitario:**
```go
// pkg/calculator/dvh_calculator_test.go
func TestCalcularArea(t *testing.T) {
    calc := NewDVHCalculator()

    area := calc.CalcularArea(1200, 800)

    expected := decimal.NewFromFloat(0.96)
    assert.Equal(t, expected, area)
}
```

### **Ejemplo de Test con Mock:**
```go
// tests/unit/application/cotizacion_service_test.go
func TestCrearCotizacion(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockRepo := mocks.NewMockCotizacionRepository(ctrl)
    mockRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

    service := services.NewCotizacionService(mockRepo, ...)

    result, err := service.CrearCotizacion(context.Background(), dto.CreateCotizacionRequest{...})

    assert.NoError(t, err)
    assert.NotNil(t, result)
}
```

---

## 🚀 Comandos Útiles (Makefile)

```makefile
.PHONY: run test build migrate

run:
	go run cmd/api/main.go

test:
	go test ./...

test-coverage:
	go test -cover ./...

build:
	go build -o bin/api cmd/api/main.go

migrate:
	./scripts/migrate.sh

seed:
	./scripts/seed.sh

mock:
	mockgen -source=internal/ports/repositories/cotizacion_repository.go \
	        -destination=tests/mocks/mock_cotizacion_repository.go

lint:
	golangci-lint run

dev:
	air # hot reload con air
```

---

## 📝 Próximos Pasos

1. ✅ Revisar estructura de carpetas
2. ⏭️ Implementar [02-fase-1-fundacion.md](./02-fase-1-fundacion.md)
3. ⏭️ Continuar con Fase 2 y 3

---

## 💡 Principios Clave

**Dependency Rule (Regla de Dependencia):**
```
HTTP → Application → Domain ← Adapters
       ↓
     Ports
```

**Flujo de dependencias:**
- ✅ Adapters dependen de Domain
- ✅ Application depende de Domain + Ports
- ✅ Domain NO depende de nadie
- ✅ HTTP depende de Application

**Regla de oro:**
> Las dependencias apuntan HACIA el dominio, nunca DESDE el dominio.
