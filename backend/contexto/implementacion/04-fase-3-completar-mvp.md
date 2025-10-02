# Fase 3: Completar MVP (Días 7-9)

## 🎯 Objetivo

Completar el MVP con funcionalidades robustas:
- ✅ CRUD completo de clientes
- ✅ Validaciones exhaustivas
- ✅ Error handling consistente
- ✅ Logging estructurado
- ✅ Middleware avanzado
- ✅ Documentación API actualizada

**Entregable:** Backend MVP production-ready

---

## ✅ Checklist de Tareas

### **Día 7: CRUD de Clientes**

- [ ] Implementar ClienteRepository completo
- [ ] Implementar ClienteService
- [ ] Implementar ClienteHandler
- [ ] Tests de clientes

### **Día 8: Validaciones y Error Handling**

- [ ] Validaciones de DTOs con validator
- [ ] Error handling consistente
- [ ] Códigos de error personalizados
- [ ] Responses de error estandarizados

### **Día 9: Logging, Middleware y Documentación**

- [ ] Logging estructurado completo
- [ ] Middleware avanzado (rate limiting básico)
- [ ] Documentación OpenAPI actualizada
- [ ] Scripts de deployment
- [ ] README completo

---

## 📋 Tareas Detalladas

### **Tarea 7.1: CRUD Completo de Clientes**

**Archivo: `internal/adapters/database/supabase/cliente_repository.go`**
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
	query := `
		SELECT id, nombre, email, telefono, empresa, created_at, updated_at
		FROM clientes
		WHERE 1=1
	`

	countQuery := `SELECT COUNT(*) FROM clientes WHERE 1=1`

	args := []interface{}{}
	argCount := 1

	// Aplicar filtros
	if filters.Query != "" {
		query += fmt.Sprintf(" AND (nombre ILIKE $%d OR empresa ILIKE $%d)", argCount, argCount)
		countQuery += fmt.Sprintf(" AND (nombre ILIKE $%d OR empresa ILIKE $%d)", argCount, argCount)
		args = append(args, "%"+filters.Query+"%")
		argCount++
	}

	// Contar total
	var total int
	if err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("error counting clientes: %w", err)
	}

	// Ordenar y paginar
	query += " ORDER BY nombre"
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, filters.Limit, filters.Offset)

	// Ejecutar query
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("error listing clientes: %w", err)
	}
	defer rows.Close()

	var clientes []*entities.Cliente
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

	return clientes, total, nil
}

func (r *SupabaseClienteRepository) Update(ctx context.Context, cliente *entities.Cliente) error {
	query := `
		UPDATE clientes
		SET nombre = $1, email = $2, telefono = $3, empresa = $4, updated_at = $5
		WHERE id = $6
	`

	result, err := r.db.Exec(ctx, query,
		cliente.Nombre,
		cliente.Email,
		cliente.Telefono,
		cliente.Empresa,
		cliente.UpdatedAt,
		cliente.ID,
	)

	if err != nil {
		return fmt.Errorf("error updating cliente: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("cliente not found")
	}

	return nil
}
```

**Archivo: `internal/application/services/cliente_service.go`**
```go
package services

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/tu-usuario/dvhpro-backend/internal/application/dto"
	"github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
	"github.com/tu-usuario/dvhpro-backend/internal/ports/repositories"
)

type ClienteService struct {
	clienteRepo repositories.ClienteRepository
}

func NewClienteService(clienteRepo repositories.ClienteRepository) *ClienteService {
	return &ClienteService{clienteRepo: clienteRepo}
}

func (s *ClienteService) CrearCliente(ctx context.Context, req dto.CreateClienteRequest) (*dto.ClienteResponse, error) {
	cliente := entities.NewCliente(req.Nombre, req.Email, req.Telefono, req.Empresa)

	if err := cliente.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	if err := s.clienteRepo.Create(ctx, cliente); err != nil {
		return nil, fmt.Errorf("error creating cliente: %w", err)
	}

	return &dto.ClienteResponse{
		ID:      cliente.ID,
		Nombre:  cliente.Nombre,
		Email:   cliente.Email,
		Telefono: cliente.Telefono,
		Empresa: cliente.Empresa,
	}, nil
}

func (s *ClienteService) ObtenerCliente(ctx context.Context, id uuid.UUID) (*dto.ClienteResponse, error) {
	cliente, err := s.clienteRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("cliente not found: %w", err)
	}

	return &dto.ClienteResponse{
		ID:      cliente.ID,
		Nombre:  cliente.Nombre,
		Email:   cliente.Email,
		Telefono: cliente.Telefono,
		Empresa: cliente.Empresa,
	}, nil
}

func (s *ClienteService) ListarClientes(ctx context.Context, query string, limit, offset int) (*dto.ClienteListResponse, error) {
	filters := repositories.ClienteFilters{
		Query:  query,
		Limit:  limit,
		Offset: offset,
	}

	clientes, total, err := s.clienteRepo.List(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("error listing clientes: %w", err)
	}

	clientesDTO := make([]dto.ClienteResponse, len(clientes))
	for i, c := range clientes {
		clientesDTO[i] = dto.ClienteResponse{
			ID:      c.ID,
			Nombre:  c.Nombre,
			Email:   c.Email,
			Telefono: c.Telefono,
			Empresa: c.Empresa,
		}
	}

	return &dto.ClienteListResponse{
		Data:   clientesDTO,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}, nil
}

func (s *ClienteService) ActualizarCliente(ctx context.Context, id uuid.UUID, req dto.UpdateClienteRequest) (*dto.ClienteResponse, error) {
	cliente, err := s.clienteRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("cliente not found: %w", err)
	}

	if req.Nombre != "" {
		cliente.Nombre = req.Nombre
	}
	if req.Email != "" {
		cliente.Email = req.Email
	}
	if req.Telefono != "" {
		cliente.Telefono = req.Telefono
	}
	if req.Empresa != "" {
		cliente.Empresa = req.Empresa
	}

	if err := cliente.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	if err := s.clienteRepo.Update(ctx, cliente); err != nil {
		return nil, fmt.Errorf("error updating cliente: %w", err)
	}

	return &dto.ClienteResponse{
		ID:      cliente.ID,
		Nombre:  cliente.Nombre,
		Email:   cliente.Email,
		Telefono: cliente.Telefono,
		Empresa: cliente.Empresa,
	}, nil
}
```

**Archivo: `internal/application/dto/cliente_dto.go`**
```go
package dto

import "github.com/google/uuid"

type CreateClienteRequest struct {
	Nombre   string `json:"nombre" validate:"required,min=2,max=255"`
	Email    string `json:"email" validate:"omitempty,email"`
	Telefono string `json:"telefono" validate:"omitempty,max=50"`
	Empresa  string `json:"empresa" validate:"omitempty,max=255"`
}

type UpdateClienteRequest struct {
	Nombre   string `json:"nombre" validate:"omitempty,min=2,max=255"`
	Email    string `json:"email" validate:"omitempty,email"`
	Telefono string `json:"telefono" validate:"omitempty,max=50"`
	Empresa  string `json:"empresa" validate:"omitempty,max=255"`
}

type ClienteResponse struct {
	ID       uuid.UUID `json:"id"`
	Nombre   string    `json:"nombre"`
	Email    string    `json:"email"`
	Telefono string    `json:"telefono"`
	Empresa  string    `json:"empresa"`
}

type ClienteListResponse struct {
	Data   []ClienteResponse `json:"data"`
	Total  int               `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}
```

**Archivo: `internal/adapters/http/handlers/cliente_handler.go`**
```go
package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/tu-usuario/dvhpro-backend/internal/application/dto"
	"github.com/tu-usuario/dvhpro-backend/internal/application/services"
)

type ClienteHandler struct {
	clienteService *services.ClienteService
}

func NewClienteHandler(clienteService *services.ClienteService) *ClienteHandler {
	return &ClienteHandler{clienteService: clienteService}
}

func (h *ClienteHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateClienteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	cliente, err := h.clienteService.CrearCliente(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, cliente)
}

func (h *ClienteHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	cliente, err := h.clienteService.ObtenerCliente(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Cliente no encontrado")
		return
	}

	respondJSON(w, http.StatusOK, cliente)
}

func (h *ClienteHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit == 0 {
		limit = 50
	}

	clientes, err := h.clienteService.ListarClientes(r.Context(), query, limit, offset)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, clientes)
}

func (h *ClienteHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	var req dto.UpdateClienteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	cliente, err := h.clienteService.ActualizarCliente(r.Context(), id, req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondJSON(w, http.StatusOK, cliente)
}
```

---

### **Tarea 8.1: Validaciones con go-playground/validator**

**Archivo: `pkg/validator/validator.go`**
```go
package validator

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate

func init() {
	validate = validator.New()
}

// Validate valida un struct usando tags de validación
func Validate(s interface{}) error {
	if err := validate.Struct(s); err != nil {
		return formatValidationError(err)
	}
	return nil
}

func formatValidationError(err error) error {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			return &ValidationError{
				Field:   e.Field(),
				Message: formatErrorMessage(e),
			}
		}
	}
	return err
}

func formatErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "es requerido"
	case "email":
		return "debe ser un email válido"
	case "min":
		return fmt.Sprintf("debe tener al menos %s caracteres", e.Param())
	case "max":
		return fmt.Sprintf("debe tener máximo %s caracteres", e.Param())
	default:
		return "no es válido"
	}
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}
```

**Usar en handlers:**
```go
import "github.com/tu-usuario/dvhpro-backend/pkg/validator"

func (h *ClienteHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateClienteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validar request
	if err := validator.Validate(req); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	cliente, err := h.clienteService.CrearCliente(r.Context(), req)
	// ...
}
```

---

### **Tarea 8.2: Error Handling Consistente**

**Archivo: `internal/application/dto/error_dto.go`**
```go
package dto

type ErrorResponse struct {
	Error   string                 `json:"error"`
	Code    string                 `json:"code,omitempty"`
	Details map[string]interface{} `json:"details,omitempty"`
}

const (
	CodeValidationError  = "VALIDATION_ERROR"
	CodeNotFound         = "NOT_FOUND"
	CodeInactiveMaterial = "INACTIVE_MATERIAL"
	CodeInvalidDimensions = "INVALID_DIMENSIONS"
	CodeClientNotFound   = "CLIENT_NOT_FOUND"
	CodeDatabaseError    = "DATABASE_ERROR"
	CodeInternalError    = "INTERNAL_ERROR"
)
```

**Archivo: `pkg/errors/errors.go`**
```go
package errors

import "fmt"

type AppError struct {
	Code       string
	Message    string
	StatusCode int
	Details    map[string]interface{}
}

func (e *AppError) Error() string {
	return e.Message
}

func NewValidationError(message string, details map[string]interface{}) *AppError {
	return &AppError{
		Code:       "VALIDATION_ERROR",
		Message:    message,
		StatusCode: 400,
		Details:    details,
	}
}

func NewNotFoundError(resource string) *AppError {
	return &AppError{
		Code:       "NOT_FOUND",
		Message:    fmt.Sprintf("%s no encontrado", resource),
		StatusCode: 404,
	}
}

func NewInternalError(message string) *AppError {
	return &AppError{
		Code:       "INTERNAL_ERROR",
		Message:    message,
		StatusCode: 500,
	}
}
```

**Actualizar handlers para usar errores estructurados:**
```go
func respondAppError(w http.ResponseWriter, err error) {
	if appErr, ok := err.(*errors.AppError); ok {
		respondJSON(w, appErr.StatusCode, dto.ErrorResponse{
			Error:   appErr.Message,
			Code:    appErr.Code,
			Details: appErr.Details,
		})
		return
	}

	// Error genérico
	respondJSON(w, http.StatusInternalServerError, dto.ErrorResponse{
		Error: "Internal server error",
		Code:  dto.CodeInternalError,
	})
}
```

---

### **Tarea 9.1: Logging Estructurado Completo**

**Archivo: `internal/adapters/logger/logger.go`**
```go
package logger

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func InitLogger(level string) {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix

	// Pretty logging en desarrollo
	if os.Getenv("ENV") == "development" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	// Configurar nivel
	logLevel, err := zerolog.ParseLevel(level)
	if err != nil {
		logLevel = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(logLevel)
}

func Info() *zerolog.Event {
	return log.Info()
}

func Error() *zerolog.Event {
	return log.Error()
}

func Debug() *zerolog.Event {
	return log.Debug()
}

func Warn() *zerolog.Event {
	return log.Warn()
}
```

**Usar en services:**
```go
import "github.com/tu-usuario/dvhpro-backend/internal/adapters/logger"

func (s *CotizacionService) CrearCotizacion(ctx context.Context, req dto.CreateCotizacionRequest) (*dto.CotizacionResponse, error) {
	logger.Info().
		Str("cliente_id", req.ClienteID.String()).
		Int("ancho_mm", req.AnchoMM).
		Int("alto_mm", req.AltoMM).
		Msg("Creando nueva cotización")

	// ...lógica...

	logger.Info().
		Str("cotizacion_id", cotizacion.ID.String()).
		Str("numero_cotizacion", cotizacion.NumeroCotizacion).
		Msg("Cotización creada exitosamente")

	return result, nil
}
```

---

### **Tarea 9.2: Actualizar Router con todas las rutas**

**Archivo: `internal/adapters/http/router.go`**
```go
package http

import (
	"github.com/go-chi/chi/v5"
	"github.com/tu-usuario/dvhpro-backend/internal/adapters/http/handlers"
)

func (s *Server) setupRoutes() {
	// Health check
	healthHandler := handlers.NewHealthHandler(s.db)
	s.router.Get("/health", healthHandler.Check)

	// API v1
	s.router.Route("/api/v1", func(r chi.Router) {
		// Precios
		precioHandler := handlers.NewPrecioHandler(s.precioService)
		r.Get("/precios/vidrios", precioHandler.GetVidrios)
		r.Get("/precios/separadores", precioHandler.GetSeparadores)
		r.Get("/precios/pulidos", precioHandler.GetPulidos)
		r.Get("/precios/sellos", precioHandler.GetSellos)

		// Clientes
		clienteHandler := handlers.NewClienteHandler(s.clienteService)
		r.Post("/clientes", clienteHandler.Create)
		r.Get("/clientes", clienteHandler.List)
		r.Get("/clientes/{id}", clienteHandler.GetByID)
		r.Put("/clientes/{id}", clienteHandler.Update)

		// Cotizaciones
		cotizacionHandler := handlers.NewCotizacionHandler(s.cotizacionService)
		r.Post("/cotizaciones", cotizacionHandler.Create)
		r.Get("/cotizaciones", cotizacionHandler.List)
		r.Get("/cotizaciones/{id}", cotizacionHandler.GetByID)
	})
}
```

---

### **Tarea 9.3: Makefile para Comandos Útiles**

**Archivo: `Makefile`**
```makefile
.PHONY: help run test build migrate seed clean lint

help: ## Muestra esta ayuda
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

run: ## Ejecuta el servidor en modo desarrollo
	go run cmd/api/main.go

test: ## Ejecuta todos los tests
	go test -v ./...

test-coverage: ## Ejecuta tests con coverage
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

build: ## Compila la aplicación
	go build -o bin/api cmd/api/main.go

migrate: ## Ejecuta las migraciones
	./scripts/migrate.sh

seed: ## Carga datos iniciales
	./scripts/seed.sh

clean: ## Limpia archivos generados
	rm -rf bin/
	rm -f coverage.out coverage.html

lint: ## Ejecuta linter
	golangci-lint run

dev: ## Ejecuta con hot reload (requiere air)
	air

docker-up: ## Levanta contenedores Docker
	docker-compose up -d

docker-down: ## Detiene contenedores Docker
	docker-compose down

.DEFAULT_GOAL := help
```

---

### **Tarea 9.4: README Completo**

**Archivo: `README.md`**
```markdown
# DVH Backend API

Backend API REST para gestión de cotizaciones de DVH (Doble Vidriado Hermético).

## 🚀 Características

- ✅ Gestión de precios de materiales (vidrios, separadores, pulidos, sellos)
- ✅ CRUD de clientes
- ✅ Creación y consulta de cotizaciones
- ✅ Cálculo automático de costos
- ✅ Arquitectura hexagonal escalable

## 🛠️ Stack Tecnológico

- **Lenguaje:** Go 1.22+
- **Framework:** Chi Router v5
- **Base de Datos:** Supabase PostgreSQL
- **Logging:** zerolog

## 📋 Requisitos

- Go 1.22 o superior
- Cuenta en Supabase
- Make (opcional)

## ⚙️ Configuración

1. Clonar el repositorio:
```bash
git clone https://github.com/tu-usuario/dvhpro-backend.git
cd dvhpro-backend
```

2. Copiar variables de entorno:
```bash
cp .env.example .env
```

3. Editar `.env` con tus credenciales de Supabase:
```env
DATABASE_URL=postgresql://postgres:[PASSWORD]@db.your-project.supabase.co:5432/postgres
SERVER_PORT=8080
LOG_LEVEL=debug
```

4. Instalar dependencias:
```bash
go mod download
```

5. Ejecutar migraciones:
```bash
make migrate
```

6. Ejecutar servidor:
```bash
make run
```

El servidor estará disponible en `http://localhost:8080`

## 📖 API Endpoints

### Health Check
```
GET /health
```

### Precios
```
GET /api/v1/precios/vidrios
GET /api/v1/precios/separadores
GET /api/v1/precios/pulidos
GET /api/v1/precios/sellos
```

### Clientes
```
POST   /api/v1/clientes
GET    /api/v1/clientes
GET    /api/v1/clientes/:id
PUT    /api/v1/clientes/:id
```

### Cotizaciones
```
POST   /api/v1/cotizaciones
GET    /api/v1/cotizaciones
GET    /api/v1/cotizaciones/:id
```

Ver documentación completa en [API Specification](./docs/api.md)

## 🧪 Tests

```bash
make test
```

Con coverage:
```bash
make test-coverage
```

## 🏗️ Arquitectura

Arquitectura hexagonal (ports & adapters):

```
cmd/api/              # Entry point
internal/
  ├── domain/         # Lógica de negocio (entities, value objects, services)
  ├── ports/          # Interfaces (repositories, services)
  ├── adapters/       # Implementaciones (database, http, logger)
  └── application/    # Casos de uso (services, DTOs)
pkg/                  # Código reutilizable (money, calculator)
```

## 📝 Comandos Útiles

```bash
make help           # Ver todos los comandos disponibles
make run            # Ejecutar servidor
make test           # Ejecutar tests
make build          # Compilar
make migrate        # Ejecutar migraciones
make clean          # Limpiar archivos generados
```

## 🚢 Deployment

Ver [Deployment Guide](./docs/deployment.md)

## 📄 Licencia

MIT
```

---

## ✅ Verificación Final MVP Completo

**1. Ejecutar todos los tests:**
```bash
make test
```

**2. Verificar coverage:**
```bash
make test-coverage
```

**3. Probar todos los endpoints:**
```bash
# Health check
curl http://localhost:8080/health

# Crear cliente
curl -X POST http://localhost:8080/api/v1/clientes \
  -H "Content-Type: application/json" \
  -d '{"nombre":"Juan Pérez","email":"juan@example.com","empresa":"Cristales SA"}'

# Listar precios
curl http://localhost:8080/api/v1/precios/vidrios

# Crear cotización
curl -X POST http://localhost:8080/api/v1/cotizaciones \
  -H "Content-Type: application/json" \
  -d '{...}'
```

**4. Verificar logs:**
- Logs estructurados aparecen correctamente
- Errores se registran con contexto

**5. Checklist final:**
- ✅ Servidor arranca sin errores
- ✅ Base de datos conectada
- ✅ Todos los endpoints responden
- ✅ Validaciones funcionan
- ✅ Errores retornan códigos consistentes
- ✅ Logs son legibles
- ✅ Tests pasan
- ✅ Documentación completa

---

## 🎉 MVP Completado

**¡Felicitaciones!** Has completado el MVP del backend DVH.

### **Lo que tienes ahora:**
- ✅ Backend funcional con arquitectura hexagonal
- ✅ API REST completa
- ✅ CRUD de clientes y cotizaciones
- ✅ Cálculo automático de costos
- ✅ Validaciones robustas
- ✅ Error handling consistente
- ✅ Logging estructurado
- ✅ Tests unitarios e integración
- ✅ Documentación completa

### **Próximos pasos (post-MVP):**
- 🔐 Implementar autenticación con Supabase Auth
- 📄 Exportación de cotizaciones a PDF
- 📱 Integración con WhatsApp para notificaciones
- 📊 Dashboard de analytics
- 🔍 Búsqueda avanzada de cotizaciones
- 🏭 Módulo de inventario

---

## 📝 Siguiente Documento

⏭️ Ver [05-testing-strategy.md](./05-testing-strategy.md) para estrategia completa de testing
