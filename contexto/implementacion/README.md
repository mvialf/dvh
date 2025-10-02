# 📚 Plan de Implementación - Backend DVH

## 🎯 Objetivo General

Implementar un backend API REST escalable para gestión de cotizaciones de DVH (Doble Vidriado Hermético) utilizando **arquitectura hexagonal** en Go.

---

## 📖 Documentos del Plan

### **[00-plan-general.md](./00-plan-general.md)**
**Visión completa del proyecto**
- Justificación de arquitectura hexagonal
- Roadmap de 3 fases (7-10 días)
- Stack tecnológico
- Puntos de extensión post-MVP
- Criterios de éxito

**⏱️ Tiempo de lectura:** 10 minutos

---

### **[01-estructura-proyecto.md](./01-estructura-proyecto.md)**
**Arquitectura y organización del código**
- Árbol completo de carpetas y archivos
- Convenciones de nombres
- Organización hexagonal (domain, ports, adapters)
- Dependencias (go.mod)
- Ejemplos de código por capa

**⏱️ Tiempo de lectura:** 15 minutos

---

### **[02-fase-1-fundacion.md](./02-fase-1-fundacion.md)** ✅ **COMPLETADA**
**Fase 1: Setup y Fundación (Días 1-3)**

**Objetivo:** Servidor funcional con DB y lógica de cálculo

**Tareas:**
- ✅ Setup proyecto Go
- ✅ Configuración de variables de entorno
- ✅ Conexión a Supabase PostgreSQL
- ✅ Migraciones SQL completas
- ✅ Tipo Money implementado
- ✅ Calculadora DVH funcional
- ✅ Servidor HTTP con health check

**Entregable:** ✅ `http://localhost:8080/health` responde correctamente

**⏱️ Tiempo de lectura:** 20 minutos
**⏱️ Tiempo de implementación:** ✅ Completado (2025-10-02)

---

### **[03-fase-2-core-mvp.md](./03-fase-2-core-mvp.md)**
**Fase 2: Core MVP (Días 4-6)**

**Objetivo:** API funcional para cotizaciones

**Tareas:**
- ✅ Domain entities y value objects
- ✅ Ports (interfaces de repositories)
- ✅ Adapters Supabase (implementación)
- ✅ Application services (casos de uso)
- ✅ HTTP handlers
- ✅ DTOs y mappers

**Entregables:**
- `POST /api/v1/cotizaciones` - Crear cotización
- `GET /api/v1/cotizaciones/:id` - Obtener cotización
- `GET /api/v1/precios/*` - Listar precios

**⏱️ Tiempo de lectura:** 25 minutos
**⏱️ Tiempo de implementación:** 3-4 días

---

### **[04-fase-3-completar-mvp.md](./04-fase-3-completar-mvp.md)**
**Fase 3: MVP Production-Ready (Días 7-9)**

**Objetivo:** Backend robusto listo para producción

**Tareas:**
- ✅ CRUD completo de clientes
- ✅ Validaciones exhaustivas con go-playground/validator
- ✅ Error handling consistente
- ✅ Logging estructurado con zerolog
- ✅ Middleware avanzado (CORS, recovery, rate limiting)
- ✅ Documentación completa
- ✅ Makefile y scripts

**Entregables:**
- API REST completa
- CRUD de clientes funcional
- Sistema de errores robusto
- Logs estructurados
- README y documentación

**⏱️ Tiempo de lectura:** 25 minutos
**⏱️ Tiempo de implementación:** 2-3 días

---

### **[05-testing-strategy.md](./05-testing-strategy.md)**
**Estrategia de Testing Completa**

**Objetivo:** Coverage > 80% en componentes críticos

**Contenido:**
- Pirámide de testing (60% unit, 30% integration, 10% e2e)
- Tests unitarios (domain, calculator, money)
- Tests de integración (repositories con DB)
- Tests E2E (endpoints completos)
- Mocks con gomock
- Scripts de coverage
- CI/CD pipeline

**⏱️ Tiempo de lectura:** 20 minutos

---

## 🚀 Quick Start

### **1. Clonar y configurar:**
```bash
git clone <repo>
cd dvhpro-backend
cp .env.example .env
# Editar .env con credenciales de Supabase
```

### **2. Instalar dependencias:**
```bash
go mod download
```

### **3. Ejecutar migraciones:**
```bash
make migrate
```

### **4. Ejecutar servidor:**
```bash
make run
```

### **5. Probar API:**
```bash
curl http://localhost:8080/health
```

---

## 📋 Orden de Lectura Recomendado

### **Para Developers que implementarán el código:**
1. ✅ `00-plan-general.md` - Entender la visión
2. ✅ `01-estructura-proyecto.md` - Entender la arquitectura
3. ✅ `02-fase-1-fundacion.md` - Implementar fase 1
4. ✅ `03-fase-2-core-mvp.md` - Implementar fase 2
5. ✅ `04-fase-3-completar-mvp.md` - Implementar fase 3
6. ✅ `05-testing-strategy.md` - Escribir tests

### **Para Product Owners/Managers:**
1. ✅ `00-plan-general.md` - Roadmap y timeline
2. ✅ Sección "Criterios de éxito" en cada fase
3. ✅ Sección "Entregables" en cada fase

### **Para Arquitectos:**
1. ✅ `00-plan-general.md` - Justificación de arquitectura
2. ✅ `01-estructura-proyecto.md` - Organización completa
3. ✅ Sección "Puntos de extensión post-MVP"

---

## ⏱️ Timeline

```
Día 1-2:   Setup + Config + Migraciones + Money + Calculator
Día 3:     Servidor HTTP + Health check + Tests unitarios básicos
Día 4:     Domain layer (entities, value objects, services)
Día 5:     Ports + Adapters (repositories)
Día 6:     Application services + HTTP handlers + Tests
Día 7:     CRUD clientes completo
Día 8:     Validaciones + Error handling + Tests integración
Día 9:     Logging + Middleware + Documentación + Scripts
```

**Total estimado:** 7-10 días de desarrollo

---

## 🎯 Criterios de Éxito del MVP

### **Funcionales:**
- [ ] Crear cotización con cálculo automático
- [ ] Consultar cotización con detalles completos
- [ ] Listar precios activos por categoría
- [ ] CRUD de clientes
- [ ] Validaciones rechazan datos inválidos

### **Técnicos:**
- [x] APIs responden < 500ms (health check funcionando)
- [ ] Tests unitarios > 80% coverage (parcial: money y calculator con tests)
- [ ] Servidor soporta 100 requests concurrentes
- [x] Zero errores no manejados (recovery middleware implementado)

### **Arquitectura:**
- [x] Dominio independiente de infraestructura
- [x] Ports claramente definidos (estructura preparada)
- [x] Adapters intercambiables (Supabase adapter implementado)
- [ ] Código testeado con mocks (parcial: tests unitarios básicos)

---

## 🔧 Stack Tecnológico

| Componente | Tecnología | Versión |
|------------|-----------|---------|
| Lenguaje | Go | 1.22+ |
| Router | Chi Router | v5 |
| Base de Datos | Supabase PostgreSQL | - |
| DB Driver | pgx | v5 |
| Decimales | shopspring/decimal | v1.3.1 |
| Logging | zerolog | v1.31.0 |
| Validación | go-playground/validator | v10 |
| Testing | testify + gomock | - |

---

## 📊 Estructura de Directorios

```
dvhpro-backend/
├── cmd/api/              # Entry point
├── internal/
│   ├── domain/           # Lógica de negocio (entities, VOs, services)
│   ├── ports/            # Interfaces (repositories)
│   ├── adapters/         # Implementaciones (DB, HTTP, logger)
│   └── application/      # Casos de uso (services, DTOs)
├── pkg/                  # Código reutilizable (money, calculator)
├── config/               # Configuración
├── migrations/           # SQL migrations
├── tests/                # Tests (unit, integration, e2e)
└── scripts/              # Scripts útiles
```

---

## 🚀 Extensiones Post-MVP

**Planeadas para después del MVP:**
- 🔐 Autenticación con Supabase Auth
- 📄 Exportación de cotizaciones a PDF
- 📱 Integración con WhatsApp/Telegram
- 📊 Dashboard de analytics
- 🔍 Búsqueda avanzada
- 🏭 Módulo de inventario
- 🤖 Sugerencias con AI

**Ventaja de arquitectura hexagonal:**
Todas estas extensiones se agregan como **nuevos adapters o services** sin modificar el dominio existente.

---

## 📝 Comandos Útiles

```bash
make run              # Ejecutar servidor
make test             # Ejecutar tests
make test-coverage    # Tests con coverage
make build            # Compilar aplicación
make migrate          # Ejecutar migraciones
make seed             # Cargar datos iniciales
make lint             # Linter
make help             # Ver todos los comandos
```

---

## 🤝 Contribuir

1. Leer `00-plan-general.md` para entender la visión
2. Seguir convenciones en `01-estructura-proyecto.md`
3. Escribir tests (ver `05-testing-strategy.md`)
4. Mantener coverage > 80%
5. Logging estructurado en todos los services

---

## 📖 Recursos Adicionales

**Arquitectura Hexagonal:**
- [Hexagonal Architecture](https://alistair.cockburn.us/hexagonal-architecture/)
- [DDD, Hexagonal, Onion, Clean, CQRS](https://herbertograca.com/2017/11/16/explicit-architecture-01-ddd-hexagonal-onion-clean-cqrs-how-i-put-it-all-together/)

**Go Best Practices:**
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

**Testing en Go:**
- [Table Driven Tests](https://dave.cheney.net/2019/05/07/prefer-table-driven-tests)
- [Testing with gomock](https://blog.codecentric.de/golang-test-mocking-with-gomock)

---

## 📞 Contacto

Para dudas sobre el plan de implementación:
- Revisar documentos en orden
- Consultar ejemplos de código en cada fase
- Verificar criterios de aceptación

---

## ✅ Checklist Final

**Antes de empezar:**
- [ ] Leer `00-plan-general.md`
- [ ] Leer `01-estructura-proyecto.md`
- [ ] Configurar entorno de desarrollo (Go 1.22+)
- [ ] Crear cuenta en Supabase
- [ ] Preparar `.env` con credenciales

**Durante implementación:**
- [ ] Seguir orden de fases (1 → 2 → 3)
- [ ] Escribir tests junto con el código
- [ ] Hacer commits frecuentes
- [ ] Verificar criterios de aceptación de cada fase

**Al finalizar MVP:**
- [ ] Todos los tests pasan
- [ ] Coverage > 80%
- [ ] README completo
- [ ] Documentación API actualizada
- [ ] Scripts de deployment listos

---

**¡Éxito con la implementación! 🚀**
