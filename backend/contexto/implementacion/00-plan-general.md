# Plan General de Implementación - Backend DVH

## 🎯 Visión del Proyecto

Desarrollar un backend API REST escalable para gestión de cotizaciones de DVH (Doble Vidriado Hermético) con arquitectura hexagonal que permita evolucionar el sistema post-MVP.

---

## 🏗️ Arquitectura Hexagonal - Justificación

### **¿Por qué Hexagonal para este proyecto?**

**Objetivo:** Crear un MVP funcional HOY con capacidad de escalar MAÑANA sin refactorizar.

### **Beneficios Inmediatos (MVP):**
- ✅ Dominio de negocio aislado de infraestructura
- ✅ Testing más fácil (mocks de ports, no de implementaciones)
- ✅ Código mantenible desde día 1
- ✅ Reglas de negocio claras y centralizadas

### **Beneficios Post-MVP (Escalabilidad):**

**1. Cambios de Infraestructura sin tocar Dominio:**
```
Actual:  Domain → SupabaseAdapter
Futuro:  Domain → PostgresNativeAdapter
         Domain → MongoDBAdapter (para analytics)
```

**2. Nuevas Integraciones como Adapters:**
```
- WhatsAppAdapter (cotizaciones vía WhatsApp)
- PDFExporterAdapter (generar documentos)
- ERPAdapter (integrar con sistemas externos)
- EmailAdapter (notificaciones)
- S3Adapter (almacenar archivos)
```

**3. Nuevos Casos de Uso sin romper existentes:**
```
- OptimizarCortesService (optimización de cortes de vidrio)
- GenerarReportesService (analytics y métricas)
- SugerenciaIAService (AI para sugerir configuraciones)
- GestionInventarioService (control de stock)
```

**4. Múltiples Interfaces (HTTP, gRPC, CLI):**
```
Domain ← HTTP Handler (API REST)
       ← gRPC Handler (microservicios)
       ← CLI Handler (scripts administrativos)
       ← WebSocket Handler (actualizaciones real-time)
```

---

## 📅 Roadmap de Implementación

### **✅ Fase 1: Fundación (Días 1-3) - COMPLETADA**
**Objetivo:** Servidor funcional con conexión a DB y lógica de cálculo

- [x] Setup proyecto Go (go mod init)
- [x] Configuración Supabase (variables entorno)
- [x] Migraciones SQL (schema + datos iniciales)
- [x] Tipo Money (manejo preciso de decimales)
- [x] Calculadora DVH (área, perímetro, costos)
- [x] main.go con servidor HTTP
- [x] Health check endpoint

**Entregable:** ✅ Servidor responde en `http://localhost:8080/health`

---

### **Fase 2: Core MVP (Días 4-6)**
**Objetivo:** CRUD de cotizaciones funcional

**Domain (Núcleo del negocio):**
- [ ] Entities: Cliente, Cotización, Precios
- [ ] Value Objects: Money, Dimensiones, Materiales
- [ ] Domain Services: CalculadoraCostos

**Ports (Contratos/Interfaces):**
- [ ] CotizacionRepository (interface)
- [ ] PrecioRepository (interface)
- [ ] ClienteRepository (interface)

**Adapters (Implementaciones):**
- [ ] SupabaseCotizacionRepository
- [ ] SupabasePrecioRepository
- [ ] SupabaseClienteRepository

**Application Services:**
- [ ] CrearCotizacionService
- [ ] ObtenerCotizacionService
- [ ] ListarPreciosService

**HTTP Handlers:**
- [ ] POST /api/v1/cotizaciones
- [ ] GET /api/v1/cotizaciones/:id
- [ ] GET /api/v1/precios/{vidrios,separadores,pulidos,sellos}

**Entregable:** API funcional para crear y consultar cotizaciones

---

### **Fase 3: Completar MVP (Días 7-9)**
**Objetivo:** Sistema robusto y production-ready

- [ ] CRUD completo de clientes
- [ ] Validaciones exhaustivas (dimensiones, materiales activos)
- [ ] Error handling consistente (códigos de error, responses)
- [ ] Logging estructurado (con niveles)
- [ ] Middleware (CORS, logging, recovery, rate limiting básico)
- [ ] Documentación OpenAPI actualizada
- [ ] Scripts de deployment

**Entregable:** Backend MVP listo para producción

---

## 📊 Métricas de Éxito del MVP

### **Funcionales:**
- ✅ Crear cotización con cálculo automático de costos
- ✅ Consultar cotización con todos los detalles
- ✅ Listar precios activos por categoría
- ✅ CRUD de clientes
- ✅ Validaciones funcionan correctamente

### **Técnicas:**
- ✅ APIs responden < 500ms
- ✅ Tests unitarios core > 80% coverage
- ✅ Servidor soporta 100 requests concurrentes
- ✅ Zero errores no manejados (panic recovery)

### **Arquitectura:**
- ✅ Dominio independiente de infraestructura
- ✅ Ports claramente definidos
- ✅ Adapters intercambiables
- ✅ Código testeado con mocks

---

## 🚀 Roadmap Post-MVP (Extensiones Futuras)

### **Features Planeadas (ejemplos de escalabilidad):**

**1. Integración WhatsApp/Telegram**
```go
// Nuevo adapter, sin tocar dominio
type WhatsAppNotifier struct {}
func (w *WhatsAppNotifier) EnviarCotizacion(ctx context.Context, cotizacion *domain.Cotizacion) error
```

**2. Exportación de Documentos**
```go
// Nuevo service
type PDFExportService struct {
    cotizacionRepo ports.CotizacionRepository
    pdfGenerator ports.PDFGenerator // nuevo port
}
```

**3. Optimización de Cortes**
```go
// Nuevo domain service
type OptimizadorCortes struct {}
func (o *OptimizadorCortes) OptimizarPlancha(cotizaciones []*domain.Cotizacion) *domain.PlanCorte
```

**4. Sistema de Inventario**
```go
// Nuevo bounded context
type InventarioService struct {
    stockRepo ports.StockRepository
    notifier ports.NotificationService
}
```

**5. Analytics y Reportes**
```go
// Nuevo read model (CQRS)
type ReportService struct {
    readModelRepo ports.ReadModelRepository // separado del write
}
```

**6. Autenticación/Autorización Compleja**
```go
// Nuevo middleware + ports
type AuthMiddleware struct {
    authService ports.AuthService // puede ser Supabase, Auth0, custom
}
```

**7. Multi-tenancy (Múltiples Empresas)**
```go
// Agregar context de tenant
type TenantContext struct {
    TenantID string
}
// Repositories filtran automáticamente por tenant
```

---

## 🛠️ Stack Tecnológico

### **Core:**
- **Lenguaje:** Go 1.22+
- **Router:** Chi Router v5
- **Base de Datos:** Supabase PostgreSQL
- **DB Driver:** pgx v5
- **Decimales:** shopspring/decimal

### **Testing:**
- **Testing:** go test (stdlib)
- **Mocks:** gomock / mockery
- **Assertions:** testify

### **Logging:**
- **Logger:** zerolog / slog (Go 1.21+)

### **Validación:**
- **Validator:** go-playground/validator v10

### **Configuración:**
- **Env:** viper / godotenv

---

## 📂 Estructura de Alto Nivel

```
dvhpro-backend/
├── cmd/
│   └── api/
│       └── main.go              # Entry point
├── internal/
│   ├── domain/                  # DOMINIO (sin dependencias externas)
│   │   ├── entities/
│   │   ├── valueobjects/
│   │   └── services/
│   ├── ports/                   # PORTS (interfaces)
│   │   ├── repositories/
│   │   └── services/
│   ├── adapters/                # ADAPTERS (implementaciones)
│   │   ├── database/
│   │   ├── http/
│   │   └── logger/
│   └── application/             # APPLICATION SERVICES (casos de uso)
│       └── services/
├── pkg/                         # SHARED (reutilizable)
│   ├── money/
│   └── calculator/
├── migrations/                  # SQL migrations
├── config/                      # Configuración
└── tests/                       # Tests de integración
```

---

## ✅ Criterios de Aceptación del MVP

### **Debe cumplir:**
1. ✅ Servidor arranca y conecta a Supabase
2. ✅ Health check responde correctamente
3. ✅ Crear cotización vía API con cálculo automático
4. ✅ Consultar cotización con detalles completos
5. ✅ Listar precios activos por categoría
6. ✅ CRUD de clientes funcional
7. ✅ Validaciones rechazan datos inválidos con mensajes claros
8. ✅ Errores devuelven responses consistentes
9. ✅ Logs estructurados permiten debugging
10. ✅ Tests unitarios de lógica de negocio pasan

### **Arquitectura:**
1. ✅ Dominio NO importa nada de adapters
2. ✅ Ports son interfaces puras
3. ✅ Adapters implementan ports
4. ✅ Dependency injection clara
5. ✅ Puedes cambiar de DB sin tocar dominio

---

## 📝 Próximos Pasos

1. ✅ Revisar este plan general
2. ⏭️ Leer [01-estructura-proyecto.md](./01-estructura-proyecto.md)
3. ⏭️ Implementar [02-fase-1-fundacion.md](./02-fase-1-fundacion.md)
4. ⏭️ Continuar con Fase 2 y 3

---

## 🎓 Recursos de Arquitectura Hexagonal

**Conceptos clave:**
- **Domain:** Lógica de negocio pura, sin dependencias externas
- **Ports:** Interfaces que definen contratos
- **Adapters:** Implementaciones concretas de ports
- **Application Services:** Orquestan casos de uso usando dominio + ports
- **Dependency Inversion:** Dominio define interfaces, adapters las implementan

**Regla de oro:**
> El dominio NUNCA importa nada de adapters. Los adapters importan del dominio.

```
✅ domain/entities/cotizacion.go → (no imports externos)
✅ ports/repositories/cotizacion.go → import "domain/entities"
✅ adapters/database/supabase_cotizacion.go → import "ports/repositories"
❌ domain/entities/cotizacion.go → import "adapters/database" (PROHIBIDO)
```
