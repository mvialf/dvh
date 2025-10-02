# Fase 1: Fundación (Días 1-3)

## 🎯 Objetivo

Crear la base del proyecto con:
- ✅ Servidor HTTP funcional
- ✅ Conexión a Supabase PostgreSQL
- ✅ Migraciones SQL ejecutadas
- ✅ Tipo Money implementado
- ✅ Calculadora DVH funcional
- ✅ Health check endpoint

**Entregable:** Servidor que responde en `http://localhost:8080/health`

---

## ✅ Checklist de Tareas

### **Día 1: Setup Inicial**

- [x] Inicializar proyecto Go
- [x] Configurar variables de entorno
- [x] Configurar conexión a Supabase
- [x] Crear migraciones SQL
- [x] Ejecutar migraciones

### **Día 2: Componentes Core**

- [x] Implementar tipo Money
- [x] Implementar calculadora DVH
- [x] Tests unitarios de calculadora
- [x] Configuración de logging

### **Día 3: Servidor HTTP**

- [x] Implementar main.go
- [x] Configurar Chi Router
- [x] Implementar health check
- [x] Middleware básico (CORS, logging, recovery)
- [x] Probar servidor completo

---

## 📋 Tareas Detalladas

### **Tarea 1.1: Inicializar Proyecto Go**

```bash
# Crear carpeta del proyecto
mkdir dvhpro-backend
cd dvhpro-backend

# Inicializar módulo Go
go mod init github.com/tu-usuario/dvhpro-backend

# Crear estructura de carpetas
mkdir -p cmd/api
mkdir -p internal/{domain/{entities,valueobjects,services},ports/repositories,adapters/{database/supabase,http/{handlers,middleware},logger},application/{services,dto}}
mkdir -p pkg/{money,calculator,validator}
mkdir -p config
mkdir -p migrations
mkdir -p tests/{integration,mocks}
mkdir -p scripts

# Instalar dependencias principales
go get github.com/go-chi/chi/v5
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/pgxpool
go get github.com/shopspring/decimal
go get github.com/joho/godotenv
go get github.com/rs/zerolog
go get github.com/google/uuid
go get github.com/go-playground/validator/v10
```

**Criterio de éxito:** `go mod tidy` sin errores

---

### **Tarea 1.2: Configurar Variables de Entorno**

**Archivo: `.env.example`**
```env
# Server
SERVER_PORT=8080
SERVER_HOST=localhost
ENV=development

# Supabase
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_ANON_KEY=your-anon-key
SUPABASE_SERVICE_KEY=your-service-key
DATABASE_URL=postgresql://postgres:[PASSWORD]@db.your-project.supabase.co:5432/postgres

# Logging
LOG_LEVEL=debug
```

**Archivo: `config/config.go`**
```go
package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Logging  LoggingConfig
}

type ServerConfig struct {
	Port string
	Host string
	Env  string
}

type DatabaseConfig struct {
	URL string
}

type LoggingConfig struct {
	Level string
}

func Load() (*Config, error) {
	// Cargar .env solo en desarrollo
	if os.Getenv("ENV") != "production" {
		if err := godotenv.Load(); err != nil {
			return nil, fmt.Errorf("error loading .env file: %w", err)
		}
	}

	config := &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Host: getEnv("SERVER_HOST", "localhost"),
			Env:  getEnv("ENV", "development"),
		},
		Database: DatabaseConfig{
			URL: getEnv("DATABASE_URL", ""),
		},
		Logging: LoggingConfig{
			Level: getEnv("LOG_LEVEL", "info"),
		},
	}

	if config.Database.URL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
```

**Criterio de éxito:** `Config.Load()` carga variables correctamente

---

### **Tarea 1.3: Configurar Conexión a Supabase**

**Archivo: `internal/adapters/database/supabase/connection.go`**
```go
package supabase

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Connection struct {
	Pool *pgxpool.Pool
}

func NewConnection(ctx context.Context, databaseURL string) (*Connection, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	// Configuraciones de pool
	config.MaxConns = 25
	config.MinConns = 5
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Verificar conexión
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Connection{Pool: pool}, nil
}

func (c *Connection) Close() {
	if c.Pool != nil {
		c.Pool.Close()
	}
}

func (c *Connection) Ping(ctx context.Context) error {
	return c.Pool.Ping(ctx)
}
```

**Criterio de éxito:** Conexión exitosa a Supabase sin errores

---

### **Tarea 1.4: Crear Migraciones SQL**

**Archivo: `migrations/001_initial_schema.sql`**
```sql
-- Extensiones necesarias
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Tabla de clientes
CREATE TABLE IF NOT EXISTS clientes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    nombre VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    telefono VARCHAR(50),
    empresa VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_clientes_nombre ON clientes(nombre);
CREATE INDEX idx_clientes_empresa ON clientes(empresa);

-- Tabla de precios de vidrios
CREATE TABLE IF NOT EXISTS precios_vidrios (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tipo_vidrio VARCHAR(100) NOT NULL,
    grosor_mm DECIMAL(5,2) NOT NULL,
    precio_m2 DECIMAL(10,2) NOT NULL,
    activo BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tipo_vidrio, grosor_mm)
);

CREATE INDEX idx_precios_vidrios_activo ON precios_vidrios(activo);

-- Tabla de precios de separadores
CREATE TABLE IF NOT EXISTS precios_separadores (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    espesor_mm DECIMAL(5,2) NOT NULL,
    color VARCHAR(50) NOT NULL,
    precio_ml DECIMAL(10,2) NOT NULL,
    activo BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(espesor_mm, color)
);

CREATE INDEX idx_precios_separadores_activo ON precios_separadores(activo);

-- Tabla de precios de pulidos
CREATE TABLE IF NOT EXISTS precios_pulidos (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tipo_pulido VARCHAR(100) NOT NULL,
    precio_ml DECIMAL(10,2) NOT NULL,
    activo BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tipo_pulido)
);

CREATE INDEX idx_precios_pulidos_activo ON precios_pulidos(activo);

-- Tabla de precios de sellos
CREATE TABLE IF NOT EXISTS precios_sellos (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tipo_sello VARCHAR(50) NOT NULL CHECK (tipo_sello IN ('primario', 'secundario')),
    subtipo VARCHAR(100) NOT NULL,
    precio_ml DECIMAL(10,2) NOT NULL,
    activo BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tipo_sello, subtipo)
);

CREATE INDEX idx_precios_sellos_activo ON precios_sellos(activo);

-- Tabla de cotizaciones
CREATE TABLE IF NOT EXISTS cotizaciones (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    numero_cotizacion VARCHAR(50) UNIQUE NOT NULL,
    cliente_id UUID NOT NULL REFERENCES clientes(id),

    -- Dimensiones
    ancho_mm INTEGER NOT NULL CHECK (ancho_mm >= 100 AND ancho_mm <= 3000),
    altura_mm INTEGER NOT NULL CHECK (altura_mm >= 100 AND altura_mm <= 2000),
    area_m2 DECIMAL(10,4) NOT NULL,
    perimetro_ml DECIMAL(10,4) NOT NULL,

    -- Referencias a materiales (guardamos histórico)
    vidrio_1_id UUID NOT NULL REFERENCES precios_vidrios(id),
    vidrio_2_id UUID NOT NULL REFERENCES precios_vidrios(id),
    separador_id UUID NOT NULL REFERENCES precios_separadores(id),
    pulido_id UUID NOT NULL REFERENCES precios_pulidos(id),
    sello_primario_id UUID NOT NULL REFERENCES precios_sellos(id),
    sello_secundario_id UUID NOT NULL REFERENCES precios_sellos(id),

    -- Precios históricos (snapshot al momento de cotizar)
    vidrio_1_precio DECIMAL(10,2) NOT NULL,
    vidrio_2_precio DECIMAL(10,2) NOT NULL,
    separador_precio DECIMAL(10,2) NOT NULL,
    pulido_precio DECIMAL(10,2) NOT NULL,
    sello_primario_precio DECIMAL(10,2) NOT NULL,
    sello_secundario_precio DECIMAL(10,2) NOT NULL,

    -- Costo total
    costo_total DECIMAL(12,2) NOT NULL,

    -- Metadatos
    estado VARCHAR(50) DEFAULT 'borrador' CHECK (estado IN ('borrador', 'enviada', 'aprobada', 'rechazada')),
    notas TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX idx_cotizaciones_cliente_id ON cotizaciones(cliente_id);
CREATE INDEX idx_cotizaciones_estado ON cotizaciones(estado);
CREATE INDEX idx_cotizaciones_created_at ON cotizaciones(created_at DESC);

-- Trigger para actualizar updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_clientes_updated_at BEFORE UPDATE ON clientes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_cotizaciones_updated_at BEFORE UPDATE ON cotizaciones
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Función para generar número de cotización automático
CREATE SEQUENCE IF NOT EXISTS cotizacion_numero_seq START 1;

CREATE OR REPLACE FUNCTION generate_numero_cotizacion()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.numero_cotizacion IS NULL OR NEW.numero_cotizacion = '' THEN
        NEW.numero_cotizacion := 'COT-' || LPAD(nextval('cotizacion_numero_seq')::TEXT, 6, '0');
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_numero_cotizacion
BEFORE INSERT ON cotizaciones
FOR EACH ROW
EXECUTE FUNCTION generate_numero_cotizacion();
```

**Archivo: `migrations/002_seed_precios.sql`**
```sql
-- Seed de precios de vidrios
INSERT INTO precios_vidrios (tipo_vidrio, grosor_mm, precio_m2, activo) VALUES
('Float Incoloro', 4.0, 45.50, TRUE),
('Float Incoloro', 6.0, 58.30, TRUE),
('Float Incoloro', 8.0, 72.10, TRUE),
('Float Bronce', 4.0, 52.20, TRUE),
('Float Bronce', 6.0, 65.80, TRUE),
('Float Gris', 4.0, 52.20, TRUE),
('Float Gris', 6.0, 65.80, TRUE),
('Laminado 3+3', 6.0, 95.00, TRUE),
('Laminado 4+4', 8.0, 120.50, TRUE);

-- Seed de precios de separadores
INSERT INTO precios_separadores (espesor_mm, color, precio_ml, activo) VALUES
(9.0, 'Negro', 7.50, TRUE),
(12.0, 'Negro', 8.75, TRUE),
(15.0, 'Negro', 10.20, TRUE),
(9.0, 'Plateado', 8.00, TRUE),
(12.0, 'Plateado', 9.30, TRUE),
(15.0, 'Plateado', 10.80, TRUE);

-- Seed de precios de pulidos
INSERT INTO precios_pulidos (tipo_pulido, precio_ml, activo) VALUES
('Pulido Recto', 12.30, TRUE),
('Pulido Bisel', 15.80, TRUE),
('Sin Pulido', 0.00, TRUE);

-- Seed de precios de sellos
INSERT INTO precios_sellos (tipo_sello, subtipo, precio_ml, activo) VALUES
('primario', 'Butilo', 4.50, TRUE),
('secundario', 'Polisulfuro', 5.20, TRUE),
('secundario', 'Silicona', 5.80, TRUE),
('secundario', 'Hotmelt', 4.90, TRUE);

-- Cliente de prueba
INSERT INTO clientes (nombre, email, telefono, empresa) VALUES
('Juan Pérez', 'juan.perez@example.com', '+54 11 1234-5678', 'Cristales del Sur SA');
```

**Script: `scripts/migrate.sh`**
```bash
#!/bin/bash

# Cargar variables de entorno
source .env

echo "Ejecutando migraciones..."

# Ejecutar migraciones en orden
psql $DATABASE_URL -f migrations/001_initial_schema.sql
psql $DATABASE_URL -f migrations/002_seed_precios.sql

echo "Migraciones completadas!"
```

```bash
chmod +x scripts/migrate.sh
./scripts/migrate.sh
```

**Criterio de éxito:** Migraciones se ejecutan sin errores, tablas creadas en Supabase

---

### **Tarea 2.1: Implementar Tipo Money**

**Archivo: `pkg/money/money.go`**
```go
package money

import (
	"database/sql/driver"
	"fmt"

	"github.com/shopspring/decimal"
)

// Money representa un valor monetario con precisión decimal
type Money struct {
	amount decimal.Decimal
}

// NewMoney crea un nuevo Money desde un float64
func NewMoney(amount float64) Money {
	return Money{amount: decimal.NewFromFloat(amount)}
}

// NewMoneyFromString crea un nuevo Money desde un string
func NewMoneyFromString(amount string) (Money, error) {
	d, err := decimal.NewFromString(amount)
	if err != nil {
		return Money{}, fmt.Errorf("invalid money string: %w", err)
	}
	return Money{amount: d}, nil
}

// NewMoneyFromDecimal crea un nuevo Money desde un decimal.Decimal
func NewMoneyFromDecimal(amount decimal.Decimal) Money {
	return Money{amount: amount}
}

// Zero retorna un Money con valor 0
func Zero() Money {
	return Money{amount: decimal.Zero}
}

// Amount retorna el valor como decimal.Decimal
func (m Money) Amount() decimal.Decimal {
	return m.amount
}

// Float64 retorna el valor como float64
func (m Money) Float64() float64 {
	f, _ := m.amount.Float64()
	return f
}

// String retorna el valor como string con 2 decimales
func (m Money) String() string {
	return m.amount.StringFixed(2)
}

// Add suma dos Money
func (m Money) Add(other Money) Money {
	return Money{amount: m.amount.Add(other.amount)}
}

// Sub resta dos Money
func (m Money) Sub(other Money) Money {
	return Money{amount: m.amount.Sub(other.amount)}
}

// Mul multiplica Money por un decimal
func (m Money) Mul(multiplier decimal.Decimal) Money {
	return Money{amount: m.amount.Mul(multiplier)}
}

// Div divide Money por un decimal
func (m Money) Div(divisor decimal.Decimal) Money {
	return Money{amount: m.amount.Div(divisor)}
}

// IsZero retorna true si el valor es 0
func (m Money) IsZero() bool {
	return m.amount.IsZero()
}

// IsPositive retorna true si el valor es > 0
func (m Money) IsPositive() bool {
	return m.amount.IsPositive()
}

// IsNegative retorna true si el valor es < 0
func (m Money) IsNegative() bool {
	return m.amount.IsNegative()
}

// GreaterThan retorna true si m > other
func (m Money) GreaterThan(other Money) bool {
	return m.amount.GreaterThan(other.amount)
}

// LessThan retorna true si m < other
func (m Money) LessThan(other Money) bool {
	return m.amount.LessThan(other.amount)
}

// Equal retorna true si m == other
func (m Money) Equal(other Money) bool {
	return m.amount.Equal(other.amount)
}

// Scan implementa sql.Scanner para leer desde DB
func (m *Money) Scan(value interface{}) error {
	if value == nil {
		m.amount = decimal.Zero
		return nil
	}

	switch v := value.(type) {
	case float64:
		m.amount = decimal.NewFromFloat(v)
	case int64:
		m.amount = decimal.NewFromInt(v)
	case string:
		d, err := decimal.NewFromString(v)
		if err != nil {
			return fmt.Errorf("failed to scan money: %w", err)
		}
		m.amount = d
	case []byte:
		d, err := decimal.NewFromString(string(v))
		if err != nil {
			return fmt.Errorf("failed to scan money: %w", err)
		}
		m.amount = d
	default:
		return fmt.Errorf("unsupported type for Money: %T", value)
	}

	return nil
}

// Value implementa driver.Valuer para escribir a DB
func (m Money) Value() (driver.Value, error) {
	return m.amount.Float64()
}
```

**Archivo: `pkg/money/money_test.go`**
```go
package money

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestNewMoney(t *testing.T) {
	m := NewMoney(100.50)
	assert.Equal(t, "100.50", m.String())
}

func TestMoneyAdd(t *testing.T) {
	m1 := NewMoney(100.50)
	m2 := NewMoney(50.25)

	result := m1.Add(m2)

	assert.Equal(t, "150.75", result.String())
}

func TestMoneyMul(t *testing.T) {
	m := NewMoney(45.50)
	area := decimal.NewFromFloat(0.96)

	result := m.Mul(area)

	assert.Equal(t, "43.68", result.String())
}

func TestMoneyComparison(t *testing.T) {
	m1 := NewMoney(100.00)
	m2 := NewMoney(50.00)

	assert.True(t, m1.GreaterThan(m2))
	assert.True(t, m2.LessThan(m1))
	assert.False(t, m1.Equal(m2))
}
```

**Criterio de éxito:** Todos los tests pasan (`go test ./pkg/money`)

---

### **Tarea 2.2: Implementar Calculadora DVH**

**Archivo: `pkg/calculator/dvh_calculator.go`**
```go
package calculator

import (
	"github.com/shopspring/decimal"
)

type DVHCalculator struct{}

func NewDVHCalculator() *DVHCalculator {
	return &DVHCalculator{}
}

// CalcularArea calcula el área en m² dado ancho y alto en mm
func (c *DVHCalculator) CalcularArea(anchoMM, altoMM int) decimal.Decimal {
	// Convertir mm a m y calcular área
	anchoM := decimal.NewFromInt(int64(anchoMM)).Div(decimal.NewFromInt(1000))
	altoM := decimal.NewFromInt(int64(altoMM)).Div(decimal.NewFromInt(1000))

	area := anchoM.Mul(altoM)
	return area.Round(4) // 4 decimales de precisión
}

// CalcularPerimetro calcula el perímetro en ml dado ancho y alto en mm
func (c *DVHCalculator) CalcularPerimetro(anchoMM, altoMM int) decimal.Decimal {
	// Perímetro = 2 * (ancho + alto) en metros lineales
	anchoM := decimal.NewFromInt(int64(anchoMM)).Div(decimal.NewFromInt(1000))
	altoM := decimal.NewFromInt(int64(altoMM)).Div(decimal.NewFromInt(1000))

	perimetro := anchoM.Add(altoM).Mul(decimal.NewFromInt(2))
	return perimetro.Round(4)
}

// ValidarDimensiones valida que las dimensiones estén en rango permitido
func (c *DVHCalculator) ValidarDimensiones(anchoMM, altoMM int) error {
	if anchoMM < 100 || anchoMM > 3000 {
		return ErrAnchoFueraDeRango
	}
	if altoMM < 100 || altoMM > 2000 {
		return ErrAltoFueraDeRango
	}
	return nil
}

// Errores
var (
	ErrAnchoFueraDeRango = &ValidationError{"ancho_mm", "debe estar entre 100 y 3000 mm"}
	ErrAltoFueraDeRango  = &ValidationError{"altura_mm", "debe estar entre 100 y 2000 mm"}
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}
```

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
		ancho    int
		alto     int
		expected string
	}{
		{"1200x800", 1200, 800, "0.9600"},
		{"1000x1000", 1000, 1000, "1.0000"},
		{"500x300", 500, 300, "0.1500"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			area := calc.CalcularArea(tt.ancho, tt.alto)
			assert.Equal(t, tt.expected, area.String())
		})
	}
}

func TestCalcularPerimetro(t *testing.T) {
	calc := NewDVHCalculator()

	tests := []struct {
		name     string
		ancho    int
		alto     int
		expected string
	}{
		{"1200x800", 1200, 800, "4.0000"},
		{"1000x1000", 1000, 1000, "4.0000"},
		{"500x300", 500, 300, "1.6000"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			perimetro := calc.CalcularPerimetro(tt.ancho, tt.alto)
			assert.Equal(t, tt.expected, perimetro.String())
		})
	}
}

func TestValidarDimensiones(t *testing.T) {
	calc := NewDVHCalculator()

	tests := []struct {
		name        string
		ancho       int
		alto        int
		shouldError bool
	}{
		{"válido", 1200, 800, false},
		{"ancho muy pequeño", 50, 800, true},
		{"ancho muy grande", 3500, 800, true},
		{"alto muy pequeño", 1200, 50, true},
		{"alto muy grande", 1200, 2500, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := calc.ValidarDimensiones(tt.ancho, tt.alto)
			if tt.shouldError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
```

**Criterio de éxito:** Todos los tests pasan (`go test ./pkg/calculator`)

---

### **Tarea 3.1: Implementar main.go**

**Archivo: `cmd/api/main.go`**
```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/tu-usuario/dvhpro-backend/config"
	"github.com/tu-usuario/dvhpro-backend/internal/adapters/database/supabase"
	httpAdapter "github.com/tu-usuario/dvhpro-backend/internal/adapters/http"
)

func main() {
	// Configurar logger
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	log.Info().Msg("Starting DVH Backend API...")

	// Cargar configuración
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Configurar nivel de log
	level, err := zerolog.ParseLevel(cfg.Logging.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	// Crear contexto para inicialización
	ctx := context.Background()

	// Conectar a base de datos
	log.Info().Msg("Connecting to database...")
	db, err := supabase.NewConnection(ctx, cfg.Database.URL)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	log.Info().Msg("Database connected successfully")

	// Crear servidor HTTP
	server := httpAdapter.NewServer(cfg, db)

	// Crear HTTP server
	httpServer := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler:      server.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Canal para errores del servidor
	serverErrors := make(chan error, 1)

	// Iniciar servidor en goroutine
	go func() {
		log.Info().Str("addr", httpServer.Addr).Msg("Starting HTTP server")
		serverErrors <- httpServer.ListenAndServe()
	}()

	// Canal para señales de interrupción
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Bloquear hasta recibir señal o error
	select {
	case err := <-serverErrors:
		log.Fatal().Err(err).Msg("Server error")

	case sig := <-shutdown:
		log.Info().Str("signal", sig.String()).Msg("Starting shutdown")

		// Contexto con timeout para shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		// Shutdown graceful
		if err := httpServer.Shutdown(ctx); err != nil {
			log.Error().Err(err).Msg("Error during shutdown")
			if err := httpServer.Close(); err != nil {
				log.Fatal().Err(err).Msg("Could not stop server gracefully")
			}
		}
	}

	log.Info().Msg("Server stopped")
}
```

**Criterio de éxito:** `go run cmd/api/main.go` arranca sin errores

---

### **Tarea 3.2: Implementar HTTP Server y Health Check**

**Archivo: `internal/adapters/http/server.go`**
```go
package http

import (
	"github.com/go-chi/chi/v5"

	"github.com/tu-usuario/dvhpro-backend/config"
	"github.com/tu-usuario/dvhpro-backend/internal/adapters/database/supabase"
	"github.com/tu-usuario/dvhpro-backend/internal/adapters/http/handlers"
	"github.com/tu-usuario/dvhpro-backend/internal/adapters/http/middleware"
)

type Server struct {
	config *config.Config
	db     *supabase.Connection
	router *chi.Mux
}

func NewServer(cfg *config.Config, db *supabase.Connection) *Server {
	s := &Server{
		config: cfg,
		db:     db,
		router: chi.NewRouter(),
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

func (s *Server) setupMiddleware() {
	s.router.Use(middleware.CORS())
	s.router.Use(middleware.Logger())
	s.router.Use(middleware.Recoverer())
}

func (s *Server) setupRoutes() {
	// Health check
	healthHandler := handlers.NewHealthHandler(s.db)
	s.router.Get("/health", healthHandler.Check)

	// API v1 routes (implementar en Fase 2)
	s.router.Route("/api/v1", func(r chi.Router) {
		// Aquí irán las rutas de la API
	})
}

func (s *Server) Router() *chi.Mux {
	return s.router
}
```

**Archivo: `internal/adapters/http/middleware/cors.go`**
```go
package middleware

import (
	"net/http"
)

func CORS() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
```

**Archivo: `internal/adapters/http/middleware/logger.go`**
```go
package middleware

import (
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
)

func Logger() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Wrapper para capturar status code
			ww := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			next.ServeHTTP(ww, r)

			log.Info().
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Int("status", ww.statusCode).
				Dur("duration", time.Since(start)).
				Msg("HTTP request")
		})
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
```

**Archivo: `internal/adapters/http/middleware/recovery.go`**
```go
package middleware

import (
	"net/http"

	"github.com/rs/zerolog/log"
)

func Recoverer() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					log.Error().
						Interface("error", err).
						Str("path", r.URL.Path).
						Msg("Panic recovered")

					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					w.Write([]byte(`{"error":"Internal server error"}`))
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}
```

**Archivo: `internal/adapters/http/handlers/health_handler.go`**
```go
package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/tu-usuario/dvhpro-backend/internal/adapters/database/supabase"
)

type HealthHandler struct {
	db *supabase.Connection
}

func NewHealthHandler(db *supabase.Connection) *HealthHandler {
	return &HealthHandler{db: db}
}

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Database  string    `json:"database"`
}

func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "connected"
	if err := h.db.Ping(ctx); err != nil {
		dbStatus = "disconnected"
	}

	response := HealthResponse{
		Status:    "ok",
		Timestamp: time.Now(),
		Database:  dbStatus,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
```

**Criterio de éxito:**
```bash
curl http://localhost:8080/health
# Responde: {"status":"ok","timestamp":"...","database":"connected"}
```

---

## ✅ Verificación Final Fase 1

**Ejecutar todos los tests:**
```bash
go test ./...
```

**Ejecutar servidor:**
```bash
go run cmd/api/main.go
```

**Probar health check:**
```bash
curl http://localhost:8080/health
```

**Resultado esperado:**
- ✅ Todos los tests pasan
- ✅ Servidor arranca sin errores
- ✅ Health check responde correctamente
- ✅ Base de datos conectada

---

---

## ✅ FASE 1 COMPLETADA

**Fecha de Completación:** 2025-10-02

### 🎉 Logros Alcanzados

✅ **Proyecto inicializado exitosamente**
- Módulo Go configurado: `github.com/mvial/dvhpro-backend`
- Todas las dependencias instaladas
- Estructura hexagonal implementada

✅ **Componentes Core funcionando**
- Tipo Money con precisión decimal (shopspring/decimal)
- Calculadora DVH con validaciones
- Tests unitarios pasando

✅ **Conexión Base de Datos**
- Pool de conexiones Supabase configurado
- Migraciones SQL ejecutadas
- Datos seed cargados

✅ **Servidor HTTP Operacional**
- Chi Router configurado
- Middleware funcional (CORS, Logger, Recovery)
- Health check endpoint respondiendo
- Graceful shutdown implementado

### 🔍 Verificación

```bash
# Tests pasan
go test ./pkg/money ./pkg/calculator

# Servidor arranca
go run cmd/api/main.go

# Health check responde
curl http://localhost:8080/health
```

### 📦 Archivos Implementados

```
✅ go.mod & go.sum
✅ config/config.go
✅ pkg/money/money.go + money_test.go
✅ pkg/calculator/dvh_calculator.go + dvh_calculator_test.go
✅ internal/adapters/database/supabase/connection.go
✅ internal/adapters/http/server.go
✅ internal/adapters/http/middleware/{cors,logger,recovery}.go
✅ internal/adapters/http/handlers/health_handler.go
✅ cmd/api/main.go
✅ migrations/001_initial_schema.sql
✅ migrations/002_seed_precios.sql
```

---

## 📝 Próximos Pasos

1. ✅ Fase 1 completada
2. ⏭️ Continuar con [03-fase-2-core-mvp.md](./03-fase-2-core-mvp.md)
