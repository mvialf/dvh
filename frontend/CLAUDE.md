# CLAUDE.md - Frontend DVHpro

> **📍 Guía Rápida** | Para documentación completa: [`docs/README.md`](./docs/README.md)

---

## 📁 Ubicación en el Monorepo

Este es el frontend del monorepo DVHpro:

```
DVHpro/
├── backend/         # API REST en Go con arquitectura hexagonal
└── frontend/        # UI en React + TypeScript + shadcn/ui (ESTE DIRECTORIO)
    ├── src/
    ├── docs/        # 📚 Documentación completa
    ├── package.json
    └── vite.config.ts
```

**Navegación:**
- **Documentación completa:** [`docs/README.md`](./docs/README.md)
- **Backend:** `../backend/README.md`
- **Comandos:** Ejecutar desde `frontend/` con `npm run <comando>`

---

## ⚠️ REGLA CRÍTICA: Linting Obligatorio

**Siempre que generes, borres o modifiques código TypeScript/React:**

```bash
npm run lint        # ESLint (calidad de código)
npx tsc --noEmit    # TypeScript check (sin compilar)
```

**🚨 NO consideres el trabajo completo hasta que AMBOS pasen sin errores.**

---

## 📦 Stack Tecnológico

**Core:** React 19.1 + TypeScript + Vite 7
**UI:** shadcn/ui + Tailwind CSS v4 + next-themes
**Estado:** Zustand
**Routing:** React Router v7
**Forms:** react-hook-form + Zod
**HTTP:** Axios
**Notifications:** Sonner

📖 **Detalles completos:** [`docs/README.md#stack-tecnológico`](./docs/README.md#🛠️-stack-tecnológico)

---

## 🚀 Comandos Esenciales

```bash
# Desarrollo
npm run dev                    # Dev server → localhost:5173
npm run build                  # Build producción
npm run lint                   # ESLint ⚠️ OBLIGATORIO
npx tsc --noEmit               # TypeScript check ⚠️ OBLIGATORIO

# shadcn/ui
npx shadcn@latest add button   # Agregar componente UI

# Dependencias
npm install <pkg>              # Nueva dependencia
```

📖 **Lista completa:** [`docs/README.md#comandos-útiles`](./docs/README.md#📋-comandos-útiles)

---

## 🏗️ Arquitectura Feature-Based

```
src/
├── components/
│   ├── ui/                      # shadcn/ui (NO editar)
│   └── shared/                  # Layout, Header, Sidebar
├── features/                    # 👈 Módulos por funcionalidad
│   ├── clientes/
│   │   ├── api/                 # clientesAPI
│   │   ├── components/          # ClienteCard, ClienteForm
│   │   ├── pages/               # ClientesPage
│   │   ├── stores/              # useClienteStore (Zustand)
│   │   └── types/               # Cliente, DTOs
│   ├── cotizaciones/            # Estructura similar
│   └── precios/                 # Estructura similar
├── hooks/                       # use-mobile.ts
├── lib/                         # utils.ts (cn, helpers)
├── App.tsx                      # Router
└── main.tsx                     # Entry point
```

### 🔄 Flujo de Datos

```
Component → Store (Zustand) → API (Axios) → Backend
    ↑                                           ↓
    └─────────── UI Update ←───────────────────┘
```

📖 **Arquitectura completa:** [`docs/02-arquitectura.md`](./docs/02-arquitectura.md)

---

## 💡 Quick Reference

### shadcn/ui

```bash
npx shadcn@latest add button    # Agregar componente
```

**Regla:** NO editar archivos en `src/components/ui/` manualmente

📖 [`docs/04-patrones-codigo.md#componentes-shadcnui`](./docs/04-patrones-codigo.md#1-componentes-shadcnui)

### Tailwind CSS

```tsx
// Utility-first
<div className="flex items-center gap-4 p-6">

// Helper cn() para condicionales
<div className={cn("base", isActive && "active")}>
```

📖 [`docs/04-patrones-codigo.md#estilos-con-tailwind`](./docs/04-patrones-codigo.md#2-estilos-con-tailwind-css)

### Zustand (Estado Global)

```tsx
// Store por feature
export const useClienteStore = create<State>((set, get) => ({
  clientes: [],
  fetchClientes: async () => { /* ... */ }
}))

// Uso en componente
const { clientes, fetchClientes } = useClienteStore()
```

📖 [`docs/04-patrones-codigo.md#manejo-de-estado`](./docs/04-patrones-codigo.md#3-manejo-de-estado-con-zustand)

### Formularios (react-hook-form + Zod)

```tsx
const schema = z.object({
  nombre: z.string().min(1),
  email: z.string().email().optional()
})

const { register, handleSubmit } = useForm({
  resolver: zodResolver(schema)
})
```

📖 [`docs/04-patrones-codigo.md#formularios`](./docs/04-patrones-codigo.md#5-formularios-con-react-hook-form--zod)

### API Calls (Axios)

```tsx
// Módulo API por feature
export const clientesAPI = {
  getAll: async (params?) => { /* ... */ },
  create: async (data) => { /* ... */ }
}

// Manejo de errores
try {
  await clientesAPI.create(data)
  toast.success('Creado')
} catch (error) {
  handleApiError(error)
}
```

📖 [`docs/07-integracion-backend.md`](./docs/07-integracion-backend.md)

### Convenciones de Nombrado

```typescript
// Componentes: PascalCase.tsx
ClienteCard.tsx

// Hooks: camelCase con 'use'
useClienteStore.ts

// Tipos: PascalCase
interface Cliente {}

// Constantes: UPPER_SNAKE_CASE
const API_URL = '...'

// Path Aliases
import { Button } from '@/components/ui/button'  // ✅
import { Button } from '../../../components'     // ❌
```

📖 [`docs/05-convenciones.md`](./docs/05-convenciones.md)

---

## 📖 Documentación Completa

| Documento | Descripción | Tiempo |
|-----------|-------------|--------|
| **[docs/README.md](./docs/README.md)** | **📚 Índice completo** | 5 min |
| [00-plan-implementacion.md](./docs/00-plan-implementacion.md) | Roadmap y fases | 12 min |
| [01-setup-inicial.md](./docs/01-setup-inicial.md) | Configuración del entorno | 15 min |
| [02-arquitectura.md](./docs/02-arquitectura.md) | Arquitectura feature-based | 18 min |
| [03-features-y-componentes.md](./docs/03-features-y-componentes.md) | Features implementados | 20 min |
| [04-patrones-codigo.md](./docs/04-patrones-codigo.md) | Patrones del stack | 15 min |
| [05-convenciones.md](./docs/05-convenciones.md) | Estándares de código | 10 min |
| [06-roadmap.md](./docs/06-roadmap.md) | Roadmap futuro | 8 min |
| [07-integracion-backend.md](./docs/07-integracion-backend.md) | Integración con API | 12 min |
| [api/clientes.md](./docs/api/clientes.md) | API de clientes | 10 min |
| [api/cotizaciones.md](./docs/api/cotizaciones.md) | API de cotizaciones | 12 min |
| [api/precios.md](./docs/api/precios.md) | API de precios | 8 min |

---

## 🎯 Estado Actual

**✅ MVP COMPLETADO (Fase 3)**

- ✅ Layout responsivo + dark mode
- ✅ Módulo Clientes (CRUD)
- ✅ Módulo Cotizaciones
- ✅ Integración con backend Go
- ✅ Validaciones (Zod)
- ✅ UI moderna (shadcn/ui + Tailwind)

**🔜 Próximas fases:**
- Fase 4: Autenticación (Supabase Auth)
- Fase 5: Exportación PDF, email, WhatsApp
- Fase 6: Optimizaciones y tests E2E

📖 **Roadmap completo:** [`docs/06-roadmap.md`](./docs/06-roadmap.md)

---

## 🔗 Enlaces Útiles

### Documentación del Proyecto
- **Backend API:** `../backend/contexto/api.md`
- **Backend CLAUDE.md:** `../CLAUDE.md` (raíz del monorepo)
- **README del proyecto:** `../README.md`

### Documentación Externa
- [React](https://react.dev) | [TypeScript](https://www.typescriptlang.org)
- [Vite](https://vitejs.dev) | [React Router](https://reactrouter.com)
- [shadcn/ui](https://ui.shadcn.com) | [Tailwind CSS](https://tailwindcss.com)
- [Zustand](https://zustand-demo.pmnd.rs) | [Axios](https://axios-http.com)
- [react-hook-form](https://react-hook-form.com) | [Zod](https://zod.dev)

---

**📌 Recuerda:** Esta es una guía rápida. Para documentación detallada, consulta [`docs/README.md`](./docs/README.md)
