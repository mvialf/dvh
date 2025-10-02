# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 📁 Estructura del Monorepo

Este es un monorepo que contiene:

```
DVHpro/
├── backend/         # API REST en Go con arquitectura hexagonal
│   ├── cmd/
│   ├── internal/
│   ├── pkg/
│   └── ...
└── frontend/        # (próximamente) UI en React + TypeScript + shadcn/ui
```

**Navegación:**
- Toda la documentación del backend está en `backend/README.md`
- Los comandos del backend se ejecutan desde `backend/` con `cd backend && make <comando>`
- El código Go está completamente en `backend/`

## Resumen del Proyecto

**Backend:** API REST para gestión de cotizaciones de DVH (Doble Vidriado Hermético) con **arquitectura hexagonal**. Sistema en producción con MVP completado (Fase 3).

**Tecnologías principales del backend:**
- Go 1.24.2
- Chi Router v5
- Supabase PostgreSQL (pgx v5)
- zerolog (logging estructurado)
- shopspring/decimal (tipo Money)

## Comandos Comunes del Backend

**Nota:** Todos los comandos se ejecutan desde la carpeta `backend/`

### Desarrollo
```bash
cd backend
make run                # Ejecutar servidor (localhost:8080)
make dev                # Hot reload con air
make test               # Ejecutar todos los tests
make test-unit          # Solo tests unitarios (-short)
make test-coverage      # Tests con coverage HTML
```

### Build y Deploy
```bash
cd backend
make build              # Compilar para tu OS
make build-linux        # Compilar para Linux (deploy)
make clean              # Limpiar binarios
```

### Calidad de Código
```bash
cd backend
make fmt                # Formatear código
make vet                # Ejecutar go vet
make lint               # Linter (requiere golangci-lint)
make check              # fmt + vet + lint + test (verificación completa)
```

### Base de Datos
Las migraciones se ejecutan manualmente con psql:
```bash
cd backend
psql $DATABASE_URL -f migrations/001_initial_schema.sql
psql $DATABASE_URL -f migrations/002_seed_precios.sql
```

### Instalación de Dependencias
```bash
cd backend
go mod download         # Descargar dependencias
go mod tidy             # Limpiar go.mod
```

## Arquitectura Hexagonal del Backend

**Regla de oro:** El dominio NUNCA importa de adapters. Las dependencias fluyen HACIA el dominio.

```
backend/
├── cmd/api/main.go                # Entry point, inicialización
├── internal/
│   ├── domain/                    # Lógica de negocio PURA (sin deps externas)
│   │   ├── entities/              # Cliente, Cotizacion, Precios
│   │   ├── valueobjects/          # Dimensiones, Materiales, ResumenCostos
│   │   └── services/              # CalculadoraCostos (domain service)
│   ├── ports/                     # Interfaces/contratos
│   │   └── repositories/          # Interfaces de repositorios
│   ├── adapters/                  # Implementaciones de infraestructura
│   │   ├── database/supabase/     # Repositories con Supabase
│   │   ├── http/                  # Server, handlers, middleware
│   │   └── logger/                # Logging con zerolog
│   └── application/               # Casos de uso (orquestan dominio)
│       ├── services/              # CotizacionService, ClienteService, PrecioService
│       └── dto/                   # Request/Response models
└── pkg/                           # Código reutilizable (no interno)
    ├── money/                     # Tipo Money con precisión decimal
    ├── calculator/                # Calculadora DVH (área, perímetro)
    ├── validator/                 # Validaciones customizadas
    └── errors/                    # Error types estructurados
```

### Flujo de Dependencias

```
HTTP Handler → Application Service → Domain Service
                      ↓                    ↓
                   Port (interface) ← Domain Entity
                      ↑
              Adapter (Supabase)
```

**Ejemplo concreto:**
- `cotizacion_handler.go` llama a `CotizacionService`
- `CotizacionService` usa `CotizacionRepository` (interface en ports/)
- `SupabaseCotizacionRepository` implementa la interface
- Domain entities (`Cotizacion`) NO conocen Supabase

### Inyección de Dependencias

Todo se inicializa en `backend/cmd/api/main.go` y `backend/internal/adapters/http/server.go`:

1. Crear conexión DB
2. Crear repositories (adapters) pasándoles el pool
3. Crear services pasándoles los repositories
4. Crear handlers pasándoles los services
5. Registrar rutas con handlers

## Patrones Clave del Proyecto

### 1. Tipo Money
Siempre usa `pkg/money.Money` para valores monetarios (nunca float64 directamente):
```go
import "github.com/mvial/dvhpro-backend/pkg/money"

precio := money.NewMoney(12500.50)
total := precio.Mul(decimal.NewFromFloat(1.5))
```

### 2. Calculadora DVH
Para cálculos de área/perímetro usa `pkg/calculator.DVHCalculator`:
```go
calc := calculator.NewDVHCalculator()
area := calc.CalcularArea(1200, 800)      // retorna decimal en m²
perimetro := calc.CalcularPerimetro(1200, 800) // retorna decimal en ml
```

### 3. Domain Service CalculadoraCostos
La lógica de cálculo de cotizaciones está en `backend/internal/domain/services/calculadora_costos.go`.
NO duplicar esta lógica en handlers o application services.

### 4. Error Handling
- Errores customizados en `backend/pkg/errors/`
- Códigos de error consistentes (ej: `CLIENTE_NOT_FOUND`)
- DTOs de error en `backend/internal/application/dto/error_dto.go`
- Helper `RespondError()` en `handlers/helpers.go`

### 5. Validaciones
- Validación de dominio en entities (ej: `Cliente.Validate()`)
- Validaciones de input con `go-playground/validator/v10`
- Package `backend/pkg/validator/` para validaciones customizadas

### 6. Logging Estructurado
Siempre usa zerolog con contexto:
```go
log.Info().
    Str("cliente_id", clienteID.String()).
    Int("ancho_mm", anchoMM).
    Msg("Creando cotización")
```

## Endpoints API Principales

**Base URL:** `http://localhost:8080/api/v1`

### Precios (solo GET)
- `GET /precios/vidrios` - Vidrios activos
- `GET /precios/separadores` - Separadores activos
- `GET /precios/pulidos` - Pulidos activos
- `GET /precios/sellos` - Sellos activos

### Clientes (CRUD completo)
- `POST /clientes` - Crear
- `GET /clientes` - Listar (con `?q=search`, `?limit=50`, `?offset=0`)
- `GET /clientes/{id}` - Obtener por ID
- `PUT /clientes/{id}` - Actualizar

### Cotizaciones (crear + consultar)
- `POST /cotizaciones` - Crear con cálculo automático
- `GET /cotizaciones` - Listar (con `?cliente_id=`, `?estado=`, `?limit=`, `?offset=`)
- `GET /cotizaciones/{id}` - Obtener por ID

## Configuración (.env)

Archivo de configuración en `backend/.env`:

Variables requeridas:
```
DATABASE_URL=postgresql://...    # URL completa de Supabase
SERVER_PORT=8080
SERVER_HOST=localhost
LOG_LEVEL=debug                  # debug|info|warn|error
ENV=development                  # development|production
```

## Convenciones de Código

### Nombrado
- Packages: singular y lowercase (`entities`, `services`)
- Archivos: snake_case (`cotizacion_service.go`)
- Structs/Interfaces: PascalCase (`CotizacionService`, `CotizacionRepository`)
- Funciones públicas: PascalCase (`NewCotizacion`)
- Funciones privadas: camelCase (`validateDimensiones`)

### Imports
Agrupa imports en 3 bloques (separados por línea en blanco):
1. Standard library
2. External packages
3. Internal packages (rutas relativas al módulo)

### Tests
- Tests unitarios: mismo package, sufijo `_test.go`
- Cobertura mínima: 80% en domain y services
- Usa testify/assert para assertions
- Mocks: usa interfaces (ports) para mockear

## Estado Actual del Proyecto

**✅ MVP COMPLETADO (Fase 3)**

Funcionalidades listas para producción:
- CRUD completo de clientes
- Creación y consulta de cotizaciones
- Cálculo automático de costos DVH
- Listado de precios activos por categoría
- Validaciones robustas (go-playground/validator)
- Error handling consistente con códigos
- Logging estructurado (zerolog)
- Filtros y paginación en listados

## Roadmap Post-MVP

Las siguientes features están planeadas pero NO implementadas:
- **Fase 4:** Autenticación/autorización (Supabase Auth)
- **Fase 5:** Exportación a PDF, email, WhatsApp
- **Fase 6:** Tests de integración completos, cache Redis, inventario

Al trabajar en nuevas features, **mantén la arquitectura hexagonal**:
- Nueva funcionalidad = nuevo port (interface) + nuevo adapter
- Lógica de negocio siempre en domain/
- Casos de uso en application/services/

## Tips para Desarrollo

1. **Antes de crear código nuevo:** Revisa si ya existe funcionalidad similar
2. **Para agregar endpoint:** Handler → Service → Repository (sigue el patrón existente)
3. **Para cambiar DB:** Solo modifica adapters/database/, domain no se toca
4. **Tests unitarios:** Mockea repositories usando las interfaces en ports/
5. **Debugging:** Aumenta LOG_LEVEL=debug en .env para logs detallados
6. **Errores de DB:** Revisa logs de Supabase y que migraciones estén aplicadas

## Documentación Adicional

- README del backend: `backend/README.md`
- Plan de implementación completo: `backend/contexto/implementacion/00-plan-general.md`
- Estructura detallada: `backend/contexto/implementacion/01-estructura-proyecto.md`
- Changelog de fases: `backend/contexto/implementacion/CHANGELOG.md`
- API specs: `backend/contexto/api.md`
- Cálculo DVH: `backend/contexto/calculator.md`
