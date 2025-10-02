# DVH Backend API

Backend API REST para gestión de cotizaciones de DVH (Doble Vidriado Hermético) con arquitectura hexagonal.

## 🚀 Características

- ✅ Gestión de precios de materiales (vidrios, separadores, pulidos, sellos)
- ✅ CRUD de clientes
- ✅ Creación y consulta de cotizaciones con cálculo automático de costos
- ✅ Arquitectura hexagonal escalable
- ✅ Tipo Money con precisión decimal

## 🛠️ Stack Tecnológico

- **Lenguaje:** Go 1.22+
- **Router:** Chi Router v5
- **Base de Datos:** Supabase PostgreSQL
- **Logging:** zerolog

## 📋 Requisitos

- Go 1.22 o superior
- Cuenta en Supabase (o PostgreSQL local)

## ⚙️ Configuración

### 1. Clonar el repositorio

```bash
git clone <repo-url>
cd DVHpro
```

### 2. Configurar variables de entorno

```bash
cp .env.example .env
```

Editar `.env` con tus credenciales:

```env
DATABASE_URL=postgresql://postgres:[PASSWORD]@db.your-project.supabase.co:5432/postgres
SERVER_PORT=8080
LOG_LEVEL=debug
```

### 3. Instalar dependencias

```bash
go mod download
```

### 4. Ejecutar migraciones

En Supabase SQL Editor o con psql:

```bash
# Schema inicial
psql $DATABASE_URL -f migrations/001_initial_schema.sql

# Datos iniciales (precios y cliente de prueba)
psql $DATABASE_URL -f migrations/002_seed_precios.sql
```

### 5. Ejecutar servidor

```bash
make run
```

El servidor estará disponible en `http://localhost:8080`

## 📖 API Endpoints

### Health Check
```
GET /health
```

Respuesta:
```json
{
  "status": "ok",
  "timestamp": "2025-10-01T...",
  "database": "connected"
}
```

### Precios
```
GET /api/v1/precios/vidrios       # Listar precios de vidrios activos
GET /api/v1/precios/separadores   # Listar precios de separadores activos
GET /api/v1/precios/pulidos       # Listar precios de pulidos activos
GET /api/v1/precios/sellos        # Listar precios de sellos activos
```

### Cotizaciones
```
POST /api/v1/cotizaciones         # Crear nueva cotización
GET  /api/v1/cotizaciones/{id}    # Obtener cotización por ID
```

**Ejemplo de request para crear cotización:**
```json
{
  "cliente_id": "uuid-del-cliente",
  "ancho_mm": 1200,
  "altura_mm": 800,
  "vidrio_1_id": "uuid-vidrio-1",
  "vidrio_2_id": "uuid-vidrio-2",
  "separador_id": "uuid-separador",
  "pulido_id": "uuid-pulido",
  "sello_primario_id": "uuid-sello-primario",
  "sello_secundario_id": "uuid-sello-secundario",
  "notas": "Notas opcionales"
}
```

### Próximamente (Fase 3)
- `POST /api/v1/clientes` - Crear cliente
- `GET /api/v1/clientes` - Listar clientes
- `PUT /api/v1/cotizaciones/{id}` - Actualizar cotización

## 🧪 Tests

Ejecutar tests unitarios:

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
cmd/api/              # Entry point (main.go)
internal/
  ├── domain/         # Lógica de negocio (entities, value objects, services)
  ├── ports/          # Interfaces (repositories)
  ├── adapters/       # Implementaciones (database, http, logger)
  └── application/    # Casos de uso (services, DTOs)
pkg/                  # Código reutilizable (money, calculator)
config/               # Configuración
migrations/           # SQL migrations
```

## 📝 Comandos Útiles

```bash
make help           # Ver todos los comandos disponibles
make run            # Ejecutar servidor
make test           # Ejecutar tests
make build          # Compilar aplicación
make clean          # Limpiar archivos generados
```

## 📊 Estado del Proyecto

### ✅ Fase 1: Fundación (Completada)
- [x] Setup proyecto Go
- [x] Configuración de variables de entorno
- [x] Conexión a Supabase
- [x] Migraciones SQL (schema + datos iniciales)
- [x] Tipo Money implementado
- [x] Calculadora DVH funcional
- [x] Servidor HTTP con health check
- [x] Middleware (CORS, logging, recovery)

### ✅ Fase 2: Core MVP (Completada)
- [x] Domain entities (Cliente, Cotizacion, Precios)
- [x] Value objects (Dimensiones, Materiales, ResumenCostos)
- [x] Domain service (CalculadoraCostos)
- [x] Ports (interfaces de repositories)
- [x] Adapters Supabase (CotizacionRepository, PrecioRepository, ClienteRepository)
- [x] Application services (CotizacionService, PrecioService)
- [x] DTOs (request/response models)
- [x] HTTP handlers para cotizaciones y precios
- [x] Rutas API v1 configuradas

### 🚧 Fase 3: MVP Completo (En Progreso)
- [ ] CRUD completo de clientes
- [ ] Validaciones robustas con validator
- [ ] Error handling consistente
- [ ] Tests unitarios e integración
- [ ] Documentación API completa

## 🚀 Roadmap Post-MVP

- 🔐 Autenticación con Supabase Auth
- 📄 Exportación de cotizaciones a PDF
- 📱 Integración con WhatsApp/Telegram
- 📊 Dashboard de analytics
- 🏭 Módulo de inventario

## 📄 Licencia

MIT

## 🤝 Contribuir

Ver documentación de implementación en `contexto/implementacion/`
