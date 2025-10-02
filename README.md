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
└── frontend/        # (próximamente) UI en React + TypeScript + shadcn/ui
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

### Frontend (Próximamente)

UI moderna con React, TypeScript y shadcn/ui para gestión de cotizaciones.

```bash
cd frontend
npm run dev
```

## 🛠️ Stack Tecnológico

### Backend
- **Lenguaje:** Go 1.24.2
- **Router:** Chi Router v5
- **Base de Datos:** Supabase PostgreSQL (pgx v5)
- **Logging:** zerolog
- **Testing:** testify

### Frontend (Planeado)
- **Framework:** React 18 + Vite
- **Lenguaje:** TypeScript
- **UI:** shadcn/ui + Tailwind CSS
- **Routing:** React Router
- **HTTP Client:** Axios
- **Forms:** React Hook Form + Zod

## 📖 Documentación

- **Backend:**
  - [README del backend](backend/README.md) - Documentación completa
  - [Plan de implementación](backend/contexto/implementacion/00-plan-general.md)
  - [Estructura del proyecto](backend/contexto/implementacion/01-estructura-proyecto.md)
  - [Documentación de la API](backend/contexto/api.md)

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

### Frontend (Próximamente)
```bash
cd frontend
npm run dev            # Servidor de desarrollo
npm run build          # Build para producción
npm run test           # Ejecutar tests
```

## 🌐 URLs en Desarrollo

- **Backend API:** http://localhost:8080
  - Health check: http://localhost:8080/health
  - API v1: http://localhost:8080/api/v1

- **Frontend:** http://localhost:5173 (próximamente)

## 🤝 Contribuir

Este es un proyecto en desarrollo activo. Ver documentación de implementación en `backend/contexto/implementacion/`.

## 📄 Licencia

MIT
