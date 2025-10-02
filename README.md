# DVHpro - Sistema de Cotización DVH

Monorepo del sistema completo de gestión de cotizaciones para Doble Vidriado Hermético (DVH).

## 📁 Estructura del Proyecto

```
DVHpro/
├── backend/         # API REST en Go con arquitectura hexagonal
│   ├── cmd/
│   ├── internal/
│   ├── pkg/
│   └── ...
└── frontend/        # UI en React + TypeScript + shadcn/ui (en desarrollo)
    ├── src/
    │   ├── features/
    │   │   ├── clientes/      ✅ COMPLETADO
    │   │   ├── cotizaciones/  ⏳ Pendiente
    │   │   └── precios/       ⏳ Pendiente
    │   └── ...
    └── ...
```

## 🚀 Quick Start

### Backend

El backend es una API REST construida con Go y arquitectura hexagonal.

```bash
cd backend
make run
```

**Documentación completa del backend:** [backend/README.md](backend/README.md)

**Características principales:**
- ✅ CRUD completo de clientes
- ✅ Creación y consulta de cotizaciones
- ✅ Cálculo automático de costos DVH
- ✅ Gestión de precios de materiales
- ✅ Validaciones robustas
- ✅ Logging estructurado
- ✅ Arquitectura hexagonal escalable

### Frontend

UI moderna con React, TypeScript y shadcn/ui para gestión de cotizaciones.

**Estado actual:** ✅ FASE 0 (100%) + FASE 1 (100%) + FASE 2 (100%) = **~60% del MVP**

```bash
cd frontend
npm install   # Primera vez
npm run dev   # Servidor de desarrollo
```

**Documentación completa del frontend:** [frontend/README.md](frontend/README.md)

**Características implementadas:**
- ✅ Setup completo Vite + React + TypeScript
- ✅ Tailwind CSS v4 + shadcn/ui con tema personalizado
- ✅ Arquitectura feature-based lista
- ✅ Layout con Sidebar y Header
- ✅ Componentes compartidos (LoadingSpinner, ErrorMessage, EmptyState)
- ✅ API client configurado con interceptors
- ✅ Tipos TypeScript completos
- ✅ Routing completo con React Router
- ✅ HomePage con cards de navegación
- ✅ **Módulo Clientes COMPLETO:**
  - CRUD completo (crear, leer, actualizar)
  - Búsqueda en tiempo real con debounce
  - Validación de formularios con Zod
  - Toasts de notificación (Sonner)
  - Estados de loading/error
- ⏳ Módulo Cotizaciones (Wizard multi-paso - pendiente)
- ⏳ Módulo Precios (pendiente)

## 🛠️ Stack Tecnológico

### Backend
- **Lenguaje:** Go 1.24.2
- **Router:** Chi Router v5
- **Base de Datos:** Supabase PostgreSQL (pgx v5)
- **Logging:** zerolog
- **Testing:** testify

### Frontend
- **Framework:** React 18 + Vite 7
- **Lenguaje:** TypeScript
- **UI:** shadcn/ui v4 + Tailwind CSS v4
- **Routing:** React Router v6
- **HTTP Client:** Axios
- **Forms:** React Hook Form + Zod
- **State:** Zustand
- **Notifications:** Sonner

## 📖 Documentación

- **Backend:**
  - [README del backend](backend/README.md) - Documentación completa
  - [Plan de implementación](backend/contexto/implementacion/00-plan-general.md)
  - [Estructura del proyecto](backend/contexto/implementacion/01-estructura-proyecto.md)
  - [Documentación de la API](backend/contexto/api.md)

- **Frontend:**
  - [README del frontend](frontend/README.md) - Documentación completa
  - [ESTADO-ACTUAL.md](frontend/ESTADO-ACTUAL.md) - ⭐ **Estado detallado y próximos pasos**
  - [Plan de implementación](frontend/docs/00-plan-implementacion.md)
  - [Arquitectura](frontend/docs/02-arquitectura.md)
  - [Features y componentes](frontend/docs/03-features-y-componentes.md)
  - [Roadmap](frontend/docs/06-roadmap.md)

- **General:**
  - [CLAUDE.md](CLAUDE.md) - Instrucciones para Claude Code

## 🔧 Comandos Útiles

### Backend
```bash
cd backend
make help              # Ver todos los comandos disponibles
make run               # Ejecutar servidor
make test              # Ejecutar tests
make build             # Compilar aplicación
make check             # fmt + vet + lint + test
```

### Frontend
```bash
cd frontend
npm install            # Instalar dependencias (primera vez)
npm run dev            # Servidor de desarrollo
npm run build          # Build para producción
npm run type-check     # Verificar tipos TypeScript
```

## 🌐 URLs en Desarrollo

- **Backend API:** http://localhost:8080
  - Health check: http://localhost:8080/health
  - API v1: http://localhost:8080/api/v1

- **Frontend:** http://localhost:5173
  - Módulo Clientes: http://localhost:5173/clientes

## 🤝 Contribuir

Este es un proyecto en desarrollo activo. Ver documentación de implementación en `backend/contexto/implementacion/`.

## 📄 Licencia

MIT
