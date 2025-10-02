# Estrategia de Testing

## 🎯 Objetivo

Establecer una estrategia de testing completa que garantice:
- ✅ Lógica de negocio correcta (tests unitarios)
- ✅ Integración con DB funcional (tests de integración)
- ✅ APIs responden correctamente (tests E2E)
- ✅ Coverage > 80% en componentes críticos

---

## 📊 Pirámide de Testing

```
        /\
       /  \      E2E Tests (10%)
      /----\     - Tests de endpoints completos
     /      \
    /--------\   Integration Tests (30%)
   /          \  - Tests con DB real
  /------------\
 /              \ Unit Tests (60%)
/________________\- Tests de lógica pura
```

---

## 🧪 Tipos de Tests

### **1. Tests Unitarios (60%)**
- **Qué testear:**
  - Lógica de dominio pura (entities, value objects, domain services)
  - Calculadora DVH
  - Tipo Money
  - Validaciones

- **Características:**
  - Sin dependencias externas
  - Rápidos (< 10ms por test)
  - Sin mocks (idealmente)

### **2. Tests de Integración (30%)**
- **Qué testear:**
  - Repositories con DB real
  - Application services con mocks de repositories
  - Flujos completos de casos de uso

- **Características:**
  - Usa DB de test (Supabase o Docker PostgreSQL)
  - Más lentos (< 100ms por test)
  - Setup y teardown de datos

### **3. Tests E2E (10%)**
- **Qué testear:**
  - Endpoints HTTP completos
  - Flujos de usuario end-to-end

- **Características:**
  - Servidor completo corriendo
  - Más lentos (< 500ms por test)
  - Integración real de todos los componentes

---

## 📋 Tests Unitarios

### **Test 1: Calculadora DVH**

**Archivo: `pkg/calculator/dvh_calculator_test.go`**
```go
package calculator

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestCalcularArea(t *testing.T) {
	calc := NewDVHCalculator()

	tests := []struct {
		name     string
		anchoMM  int
		altoMM   int
		expected string
	}{
		{"Ventana estándar 1200x800", 1200, 800, "0.9600"},
		{"Cuadrado perfecto 1000x1000", 1000, 1000, "1.0000"},
		{"Ventana pequeña 500x300", 500, 300, "0.1500"},
		{"Ventana grande 2000x1500", 2000, 1500, "3.0000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			area := calc.CalcularArea(tt.anchoMM, tt.altoMM)
			assert.Equal(t, tt.expected, area.String())
		})
	}
}

func TestCalcularPerimetro(t *testing.T) {
	calc := NewDVHCalculator()

	tests := []struct {
		name     string
		anchoMM  int
		altoMM   int
		expected string
	}{
		{"Ventana 1200x800", 1200, 800, "4.0000"},
		{"Cuadrado 1000x1000", 1000, 1000, "4.0000"},
		{"Ventana 500x300", 500, 300, "1.6000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			perimetro := calc.CalcularPerimetro(tt.anchoMM, tt.altoMM)
			assert.Equal(t, tt.expected, perimetro.String())
		})
	}
}

func TestValidarDimensiones(t *testing.T) {
	calc := NewDVHCalculator()

	tests := []struct {
		name        string
		anchoMM     int
		altoMM      int
		shouldError bool
		errorMsg    string
	}{
		{"Dimensiones válidas", 1200, 800, false, ""},
		{"Ancho muy pequeño", 50, 800, true, "ancho_mm"},
		{"Ancho muy grande", 3500, 800, true, "ancho_mm"},
		{"Alto muy pequeño", 1200, 50, true, "altura_mm"},
		{"Alto muy grande", 1200, 2500, true, "altura_mm"},
		{"Dimensiones mínimas válidas", 100, 100, false, ""},
		{"Dimensiones máximas válidas", 3000, 2000, false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := calc.ValidarDimensiones(tt.anchoMM, tt.altoMM)
			if tt.shouldError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func BenchmarkCalcularArea(b *testing.B) {
	calc := NewDVHCalculator()
	for i := 0; i < b.N; i++ {
		calc.CalcularArea(1200, 800)
	}
}
```

---

### **Test 2: Tipo Money**

**Archivo: `pkg/money/money_test.go`**
```go
package money

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		expected string
	}{
		{"Entero", 100.0, "100.00"},
		{"Con decimales", 100.50, "100.50"},
		{"Muchos decimales", 100.123456, "100.12"},
		{"Zero", 0.0, "0.00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewMoney(tt.value)
			assert.Equal(t, tt.expected, m.String())
		})
	}
}

func TestMoneyOperations(t *testing.T) {
	t.Run("Add", func(t *testing.T) {
		m1 := NewMoney(100.50)
		m2 := NewMoney(50.25)
		result := m1.Add(m2)
		assert.Equal(t, "150.75", result.String())
	})

	t.Run("Sub", func(t *testing.T) {
		m1 := NewMoney(100.00)
		m2 := NewMoney(30.50)
		result := m1.Sub(m2)
		assert.Equal(t, "69.50", result.String())
	})

	t.Run("Mul", func(t *testing.T) {
		m := NewMoney(45.50)
		multiplier := decimal.NewFromFloat(0.96)
		result := m.Mul(multiplier)
		assert.Equal(t, "43.68", result.String())
	})

	t.Run("Div", func(t *testing.T) {
		m := NewMoney(100.00)
		divisor := decimal.NewFromInt(2)
		result := m.Div(divisor)
		assert.Equal(t, "50.00", result.String())
	})
}

func TestMoneyComparison(t *testing.T) {
	m1 := NewMoney(100.00)
	m2 := NewMoney(50.00)
	m3 := NewMoney(100.00)

	assert.True(t, m1.GreaterThan(m2))
	assert.True(t, m2.LessThan(m1))
	assert.True(t, m1.Equal(m3))
	assert.False(t, m1.Equal(m2))
}

func TestMoneyFromString(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expected    string
		shouldError bool
	}{
		{"Valid", "123.45", "123.45", false},
		{"Integer", "100", "100.00", false},
		{"Invalid", "abc", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := NewMoneyFromString(tt.input)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, m.String())
			}
		})
	}
}
```

---

### **Test 3: Domain Service - Calculadora de Costos**

**Archivo: `internal/domain/services/calculadora_costos_test.go`**
```go
package services

import (
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
	"github.com/tu-usuario/dvhpro-backend/pkg/money"
)

func TestCalcularCotizacion(t *testing.T) {
	calc := NewCalculadoraCostos()

	// Crear materiales de prueba
	vidrio1 := &entities.PrecioVidrio{
		ID:         uuid.New(),
		TipoVidrio: "Float Incoloro",
		GrosorMM:   decimal.NewFromFloat(4.0),
		PrecioM2:   money.NewMoney(45.50),
		Activo:     true,
	}

	vidrio2 := &entities.PrecioVidrio{
		ID:         uuid.New(),
		TipoVidrio: "Float Incoloro",
		GrosorMM:   decimal.NewFromFloat(4.0),
		PrecioM2:   money.NewMoney(45.50),
		Activo:     true,
	}

	separador := &entities.PrecioSeparador{
		ID:        uuid.New(),
		EspesorMM: decimal.NewFromFloat(12.0),
		Color:     "Negro",
		PrecioML:  money.NewMoney(8.75),
		Activo:    true,
	}

	pulido := &entities.PrecioPulido{
		ID:         uuid.New(),
		TipoPulido: "Pulido Recto",
		PrecioML:   money.NewMoney(12.30),
		Activo:     true,
	}

	selloPrimario := &entities.PrecioSello{
		ID:        uuid.New(),
		TipoSello: "primario",
		Subtipo:   "Butilo",
		PrecioML:  money.NewMoney(4.50),
		Activo:    true,
	}

	selloSecundario := &entities.PrecioSello{
		ID:        uuid.New(),
		TipoSello: "secundario",
		Subtipo:   "Polisulfuro",
		PrecioML:  money.NewMoney(5.20),
		Activo:    true,
	}

	// Calcular cotización
	dimensiones, materiales, resumen, err := calc.CalcularCotizacion(
		1200, 800,
		vidrio1, vidrio2, separador, pulido, selloPrimario, selloSecundario,
	)

	// Assertions
	assert.NoError(t, err)

	// Verificar dimensiones
	assert.Equal(t, 1200, dimensiones.AnchoMM)
	assert.Equal(t, 800, dimensiones.AltoMM)
	assert.Equal(t, "0.9600", dimensiones.AreaM2.String())
	assert.Equal(t, "4.0000", dimensiones.PerimetroML.String())

	// Verificar materiales
	assert.Equal(t, vidrio1.ID, materiales.Vidrio1.ID)
	assert.Equal(t, vidrio2.ID, materiales.Vidrio2.ID)

	// Verificar costos
	assert.Len(t, resumen.Items, 6)

	// Costo total esperado:
	// Vidrio1: 45.50 * 0.96 = 43.68
	// Vidrio2: 45.50 * 0.96 = 43.68
	// Separador: 8.75 * 4.0 = 35.00
	// Pulido: 12.30 * 4.0 = 49.20
	// Sello primario: 4.50 * 4.0 = 18.00
	// Sello secundario: 5.20 * 4.0 = 20.80
	// Total: 210.36
	expectedTotal := money.NewMoney(210.36)
	assert.True(t, resumen.Total.Equal(expectedTotal))
}

func TestCalcularCotizacionDimensionesInvalidas(t *testing.T) {
	calc := NewCalculadoraCostos()

	// Crear materiales dummy
	vidrio := &entities.PrecioVidrio{
		ID:       uuid.New(),
		PrecioM2: money.NewMoney(45.50),
		Activo:   true,
	}

	tests := []struct {
		name    string
		anchoMM int
		altoMM  int
	}{
		{"Ancho muy pequeño", 50, 800},
		{"Ancho muy grande", 3500, 800},
		{"Alto muy pequeño", 1200, 50},
		{"Alto muy grande", 1200, 2500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := calc.CalcularCotizacion(
				tt.anchoMM, tt.altoMM,
				vidrio, vidrio, nil, nil, nil, nil,
			)
			assert.Error(t, err)
		})
	}
}
```

---

## 🔗 Tests de Integración

### **Test 4: Repository con DB Real**

**Archivo: `tests/integration/precio_repository_test.go`**
```go
package integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tu-usuario/dvhpro-backend/internal/adapters/database/supabase"
)

func TestPrecioRepository_GetVidrios(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	// Setup
	db := setupTestDB(t)
	defer db.Close()

	repo := supabase.NewSupabasePrecioRepository(db.Pool)

	// Test
	vidrios, err := repo.GetVidrios(context.Background())

	// Assertions
	require.NoError(t, err)
	assert.NotEmpty(t, vidrios)

	// Verificar que todos están activos
	for _, v := range vidrios {
		assert.True(t, v.Activo)
		assert.NotEmpty(t, v.TipoVidrio)
		assert.True(t, v.PrecioM2.IsPositive())
	}
}

func TestPrecioRepository_GetVidrioByID(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	// Setup
	db := setupTestDB(t)
	defer db.Close()

	repo := supabase.NewSupabasePrecioRepository(db.Pool)

	// Primero obtener un vidrio existente
	vidrios, err := repo.GetVidrios(context.Background())
	require.NoError(t, err)
	require.NotEmpty(t, vidrios)

	vidrio := vidrios[0]

	// Test
	result, err := repo.GetVidrioByID(context.Background(), vidrio.ID)

	// Assertions
	require.NoError(t, err)
	assert.Equal(t, vidrio.ID, result.ID)
	assert.Equal(t, vidrio.TipoVidrio, result.TipoVidrio)
	assert.True(t, vidrio.PrecioM2.Equal(result.PrecioM2))
}
```

**Archivo: `tests/integration/setup_test.go`**
```go
package integration

import (
	"context"
	"testing"

	"github.com/tu-usuario/dvhpro-backend/config"
	"github.com/tu-usuario/dvhpro-backend/internal/adapters/database/supabase"
)

func setupTestDB(t *testing.T) *supabase.Connection {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	db, err := supabase.NewConnection(context.Background(), cfg.Database.URL)
	if err != nil {
		t.Fatalf("Failed to connect to test DB: %v", err)
	}

	return db
}
```

---

### **Test 5: Application Service con Mocks**

**Archivo: `tests/unit/application/cotizacion_service_test.go`**
```go
package application

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/tu-usuario/dvhpro-backend/internal/application/dto"
	"github.com/tu-usuario/dvhpro-backend/internal/application/services"
	"github.com/tu-usuario/dvhpro-backend/internal/domain/entities"
	"github.com/tu-usuario/dvhpro-backend/pkg/money"
	"github.com/tu-usuario/dvhpro-backend/tests/mocks"
)

func TestCotizacionService_CrearCotizacion(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Setup mocks
	mockCotizacionRepo := mocks.NewMockCotizacionRepository(ctrl)
	mockPrecioRepo := mocks.NewMockPrecioRepository(ctrl)
	mockClienteRepo := mocks.NewMockClienteRepository(ctrl)

	// Cliente de prueba
	clienteID := uuid.New()
	cliente := &entities.Cliente{
		ID:     clienteID,
		Nombre: "Juan Pérez",
		Email:  "juan@example.com",
	}

	// Precios de prueba
	vidrio := &entities.PrecioVidrio{
		ID:       uuid.New(),
		PrecioM2: money.NewMoney(45.50),
		Activo:   true,
	}

	// Expectations
	mockClienteRepo.EXPECT().
		GetByID(gomock.Any(), clienteID).
		Return(cliente, nil)

	mockPrecioRepo.EXPECT().
		GetVidrioByID(gomock.Any(), gomock.Any()).
		Return(vidrio, nil).
		Times(2)

	mockPrecioRepo.EXPECT().
		GetSeparadorByID(gomock.Any(), gomock.Any()).
		Return(&entities.PrecioSeparador{
			ID:       uuid.New(),
			PrecioML: money.NewMoney(8.75),
			Activo:   true,
		}, nil)

	// ... (más expectations para otros materiales)

	mockCotizacionRepo.EXPECT().
		Create(gomock.Any(), gomock.Any()).
		Return(nil)

	// Service
	service := services.NewCotizacionService(
		mockCotizacionRepo,
		mockPrecioRepo,
		mockClienteRepo,
	)

	// Request
	req := dto.CreateCotizacionRequest{
		ClienteID:         clienteID,
		AnchoMM:           1200,
		AltoMM:            800,
		Vidrio1ID:         uuid.New(),
		Vidrio2ID:         uuid.New(),
		SeparadorID:       uuid.New(),
		PulidoID:          uuid.New(),
		SelloPrimarioID:   uuid.New(),
		SelloSecundarioID: uuid.New(),
	}

	// Execute
	result, err := service.CrearCotizacion(context.Background(), req)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, clienteID, result.Cliente.ID)
	assert.Equal(t, 1200, result.Dimensiones.AnchoMM)
}
```

**Generar mocks:**
```bash
mockgen -source=internal/ports/repositories/cotizacion_repository.go \
        -destination=tests/mocks/mock_cotizacion_repository.go

mockgen -source=internal/ports/repositories/precio_repository.go \
        -destination=tests/mocks/mock_precio_repository.go

mockgen -source=internal/ports/repositories/cliente_repository.go \
        -destination=tests/mocks/mock_cliente_repository.go
```

---

## 🌐 Tests E2E

### **Test 6: Endpoints HTTP**

**Archivo: `tests/e2e/cotizacion_e2e_test.go`**
```go
package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tu-usuario/dvhpro-backend/internal/application/dto"
)

func TestCreateCotizacion_E2E(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping E2E test")
	}

	// Setup server
	server := setupTestServer(t)
	defer server.Close()

	// 1. Crear cliente
	clienteReq := dto.CreateClienteRequest{
		Nombre:  "Juan Pérez",
		Email:   "juan@example.com",
		Empresa: "Cristales SA",
	}
	clienteBody, _ := json.Marshal(clienteReq)

	resp, err := http.Post(
		server.URL+"/api/v1/clientes",
		"application/json",
		bytes.NewBuffer(clienteBody),
	)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var clienteResp dto.ClienteResponse
	json.NewDecoder(resp.Body).Decode(&clienteResp)
	resp.Body.Close()

	// 2. Obtener IDs de materiales
	vidrios := getVidrios(t, server.URL)
	require.NotEmpty(t, vidrios)

	// 3. Crear cotización
	cotizacionReq := dto.CreateCotizacionRequest{
		ClienteID:         clienteResp.ID,
		AnchoMM:           1200,
		AltoMM:            800,
		Vidrio1ID:         vidrios[0].ID,
		Vidrio2ID:         vidrios[0].ID,
		SeparadorID:       uuid.New(), // Obtener de API
		PulidoID:          uuid.New(),
		SelloPrimarioID:   uuid.New(),
		SelloSecundarioID: uuid.New(),
	}
	cotizacionBody, _ := json.Marshal(cotizacionReq)

	resp, err = http.Post(
		server.URL+"/api/v1/cotizaciones",
		"application/json",
		bytes.NewBuffer(cotizacionBody),
	)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var cotizacionResp dto.CotizacionResponse
	json.NewDecoder(resp.Body).Decode(&cotizacionResp)
	resp.Body.Close()

	// Assertions
	assert.NotEmpty(t, cotizacionResp.ID)
	assert.NotEmpty(t, cotizacionResp.NumeroCotizacion)
	assert.Equal(t, "0.9600", cotizacionResp.Dimensiones.AreaM2)
	assert.True(t, len(cotizacionResp.Costos.Items) > 0)
}

func setupTestServer(t *testing.T) *httptest.Server {
	// Setup completo del servidor
	// ... (implementación)
	return httptest.NewServer(nil)
}

func getVidrios(t *testing.T, baseURL string) []dto.PrecioVidrioResponse {
	resp, err := http.Get(baseURL + "/api/v1/precios/vidrios")
	require.NoError(t, err)
	defer resp.Body.Close()

	var vidrios []dto.PrecioVidrioResponse
	json.NewDecoder(resp.Body).Decode(&vidrios)
	return vidrios
}
```

---

## 📊 Coverage y Métricas

### **Script: `scripts/test-coverage.sh`**
```bash
#!/bin/bash

echo "Running tests with coverage..."

# Tests unitarios
go test -coverprofile=coverage-unit.out ./pkg/... ./internal/domain/...

# Tests de integración
go test -coverprofile=coverage-integration.out ./tests/integration/...

# Tests E2E
go test -coverprofile=coverage-e2e.out ./tests/e2e/...

# Combinar coverage
echo "mode: set" > coverage.out
grep -h -v "mode: set" coverage-*.out >> coverage.out

# Generar reporte HTML
go tool cover -html=coverage.out -o coverage.html

# Mostrar resumen
go tool cover -func=coverage.out | tail -1

echo "Coverage report generated: coverage.html"
```

### **Objetivos de Coverage:**
- **Domain (entities, value objects, services):** > 90%
- **Calculator y Money:** > 95%
- **Application services:** > 80%
- **Repositories:** > 70% (tests de integración)
- **Handlers:** > 60% (tests E2E)

---

## 🚀 Ejecutar Tests

### **Comando único:**
```bash
make test
```

### **Por categoría:**
```bash
# Solo tests unitarios (rápidos)
go test -short ./...

# Tests de integración (requiere DB)
go test -run Integration ./tests/integration/...

# Tests E2E (servidor completo)
go test ./tests/e2e/...
```

### **Con coverage:**
```bash
./scripts/test-coverage.sh
```

### **CI/CD Pipeline:**
```yaml
# .github/workflows/test.yml
name: Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2

      - name: Set up Go
        uses: actions/setup-go@v2
        with:
          go-version: 1.22

      - name: Run tests
        run: go test -v -race -coverprofile=coverage.out ./...

      - name: Upload coverage
        uses: codecov/codecov-action@v2
        with:
          file: ./coverage.out
```

---

## ✅ Checklist de Testing

### **Antes de cada commit:**
- [ ] Todos los tests unitarios pasan
- [ ] Coverage no disminuye

### **Antes de cada PR:**
- [ ] Todos los tests (unit + integration + e2e) pasan
- [ ] Coverage > 80% en componentes críticos
- [ ] No hay tests flakey (intermitentes)

### **Antes de deployment:**
- [ ] Todos los tests pasan en CI/CD
- [ ] Tests de smoke en staging
- [ ] Métricas de performance OK (< 500ms endpoints)

---

## 📝 Conclusión

Esta estrategia de testing garantiza:
- ✅ Lógica de negocio correcta y testeada
- ✅ Integración con infraestructura validada
- ✅ APIs funcionan end-to-end
- ✅ Confianza para refactorizar y escalar
- ✅ Detección temprana de regresiones

**Próximo paso:** Implementar tests mientras desarrollas cada componente en las Fases 1-3.
