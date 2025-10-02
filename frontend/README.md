# DVHpro Frontend

Interfaz de usuario moderna para el sistema de gestión de cotizaciones DVH construida con React, TypeScript y shadcn/ui.

## 🚀 Estado del Proyecto

**✅ FASES 0, 1, 2 y 3 COMPLETADAS - FASE 4 PENDIENTE**

**Progreso general:** ~80% del MVP total

### ✅ Completado

**FASE 0 - Setup Inicial (100%)**
- ✅ Proyecto Vite + React + TypeScript creado
- ✅ Tailwind CSS v4 + PostCSS configurado
- ✅ shadcn/ui con tema personalizado aplicado (Montserrat, colores profesionales)
- ✅ 14 componentes shadcn instalados (button, input, label, card, form, table, dialog, select, sonner, separator, tabs, alert, badge, progress)
- ✅ Path alias `@/` configurado en tsconfig y vite.config
- ✅ Dependencias principales instaladas:
  - react-router-dom (routing)
  - axios (HTTP client)
  - react-hook-form + @hookform/resolvers + zod (formularios y validación)
  - zustand (state management)
  - date-fns (manejo de fechas)
  - lucide-react (iconos)
- ✅ Estructura de carpetas feature-based completa
- ✅ Archivos base implementados:
  - `lib/api/client.ts` - Axios con interceptors
  - `types/index.ts` - Tipos completos (Clientes, Cotizaciones, Precios)
  - `lib/utils/format.ts` - Utilidades de formato
  - `lib/constants/index.ts` - Constantes globales
  - `hooks/useDebounce.ts` - Hook de debounce
- ✅ Variables de entorno (.env.local)
- ✅ Build verificado exitosamente

**FASE 1 - Base de Aplicación (100%)**
- ✅ Layout completo implementado:
  - `components/shared/Layout.tsx` - Layout principal con Outlet
  - `components/shared/Sidebar.tsx` - Navegación lateral con NavLink
  - `components/shared/Header.tsx` - Header global
- ✅ Componentes compartidos:
  - `components/shared/LoadingSpinner.tsx`
  - `components/shared/ErrorMessage.tsx`
  - `components/shared/EmptyState.tsx`
- ✅ Routing con React Router completo
- ✅ HomePage con cards de navegación
- ✅ NotFoundPage

**FASE 2 - Módulo Clientes (100%)**
- ✅ Types y Schemas Zod (`features/clientes/types/schemas.ts`)
- ✅ API Layer (`features/clientes/api/clientes.api.ts`) con:
  - `getAll(filters)` - Lista con búsqueda y paginación
  - `getById(id)` - Obtener por ID
  - `create(data)` - Crear cliente
  - `update(id, data)` - Actualizar cliente
- ✅ Custom Hooks:
  - `useClientes` - Fetch lista con filtros
  - `useCliente` - Fetch por ID
  - `useCreateCliente` - Mutation crear
  - `useUpdateCliente` - Mutation actualizar
  - `useClienteSearch` - Búsqueda con debounce
- ✅ Componentes:
  - `ClientesList` - Tabla con búsqueda en tiempo real
  - `ClienteForm` - Formulario React Hook Form + Zod
  - `ClienteCard` - Card de detalle con información completa
- ✅ Páginas:
  - `ClientesPage` - Lista principal
  - `ClienteFormPage` - Crear/Editar
  - `ClienteDetailPage` - Vista detalle
- ✅ Routing completo:
  - `/clientes` - Lista
  - `/clientes/nuevo` - Crear
  - `/clientes/:id` - Detalle
  - `/clientes/:id/editar` - Editar
- ✅ Toaster (Sonner) integrado para notificaciones
- ✅ Build verificado sin errores TypeScript

**FASE 3 - Módulo Cotizaciones (100%)**
- ✅ Types y Schemas Zod (schemas por step del wizard)
- ✅ API Layer:
  - `cotizaciones.api.ts` - getAll, getById, create
  - `precios.api.ts` - getVidrios, getSeparadores, getPulidos, getSellos
- ✅ Custom Hooks:
  - `useCotizaciones` - Fetch lista con filtros
  - `useCotizacion` - Fetch por ID
  - `useCreateCotizacion` - Mutation crear
  - `usePrecios` - Fetch todos los precios en paralelo
  - `useCotizacionFilters` - Manejo de filtros con estado
- ✅ Wizard Multi-Paso (4 steps):
  - `Step1Cliente` - Select de clientes + botón crear nuevo
  - `Step2Dimensiones` - Inputs numéricos + preview visual + cálculos automáticos
  - `Step3Materiales` - 6 selects (vidrios, separador, pulido, sellos primario/secundario)
  - `Step4Resumen` - Vista previa completa + campo notas + creación
- ✅ Componentes:
  - `CotizacionWizard` - Container con progress bar y navegación
  - `CotizacionesList` - Tabla con filtros por estado y badges
  - `CotizacionDetail` - Vista detalle con cliente, dimensiones, materiales y costos
  - `CostosSummary` - Resumen de costos con desglose por items
  - `MaterialSelector` - Selector reutilizable con precios
- ✅ Páginas:
  - `CotizacionesPage` - Lista con filtros por estado
  - `NuevaCotizacionPage` - Wizard de creación
  - `CotizacionDetailPage` - Vista detalle completa
- ✅ Routing completo:
  - `/cotizaciones` - Lista
  - `/cotizaciones/nueva` - Wizard
  - `/cotizaciones/:id` - Detalle
- ✅ Componente textarea de shadcn instalado
- ✅ Build verificado sin errores TypeScript (21 archivos nuevos)

### 📋 Pendiente

**FASE 4 - Módulo Precios (0%)**
- [ ] Componentes y Página

**FASE 5 - Refinamiento (0%)**
- [ ] UX Improvements
- [ ] Error handling refinado
- [ ] Testing manual completo

## 🛠️ Stack Tecnológico

- **Framework:** React 18
- **Build Tool:** Vite 7
- **Lenguaje:** TypeScript
- **UI Components:** shadcn/ui v4 + Radix UI
- **Styling:** Tailwind CSS v4
- **Routing:** React Router v6
- **HTTP Client:** Axios
- **Forms:** React Hook Form + Zod
- **State Management:** Zustand
- **Icons:** Lucide React
- **Date Utils:** date-fns

## 📁 Estructura del Proyecto

```
frontend/
├── src/
│   ├── components/
│   │   ├── ui/                    # shadcn components (auto-generados)
│   │   └── shared/                # Componentes compartidos custom
│   │       ├── Layout.tsx         ✅
│   │       ├── Sidebar.tsx        ✅
│   │       ├── Header.tsx         ✅
│   │       ├── LoadingSpinner.tsx ✅
│   │       ├── ErrorMessage.tsx   ✅
│   │       └── EmptyState.tsx     ✅
│   ├── features/
│   │   ├── clientes/              ✅ COMPLETADO
│   │   │   ├── components/
│   │   │   │   ├── ClienteForm.tsx        ✅
│   │   │   │   ├── ClientesList.tsx       ✅
│   │   │   │   ├── ClienteCard.tsx        ✅
│   │   │   │   └── index.ts               ✅
│   │   │   ├── hooks/
│   │   │   │   ├── useClientes.ts         ✅
│   │   │   │   ├── useCliente.ts          ✅
│   │   │   │   ├── useCreateCliente.ts    ✅
│   │   │   │   ├── useUpdateCliente.ts    ✅
│   │   │   │   ├── useClienteSearch.ts    ✅
│   │   │   │   └── index.ts               ✅
│   │   │   ├── types/
│   │   │   │   └── schemas.ts             ✅
│   │   │   ├── api/
│   │   │   │   └── clientes.api.ts        ✅
│   │   │   └── pages/
│   │   │       ├── ClientesPage.tsx       ✅
│   │   │       ├── ClienteDetailPage.tsx  ✅
│   │   │       ├── ClienteFormPage.tsx    ✅
│   │   │       └── index.ts               ✅
│   │   ├── cotizaciones/          ✅ COMPLETADO
│   │   │   ├── components/
│   │   │   │   ├── CotizacionWizard/
│   │   │   │   │   ├── index.tsx          ✅
│   │   │   │   │   ├── Step1Cliente.tsx   ✅
│   │   │   │   │   ├── Step2Dimensiones.tsx ✅
│   │   │   │   │   ├── Step3Materiales.tsx ✅
│   │   │   │   │   └── Step4Resumen.tsx   ✅
│   │   │   │   ├── CotizacionesList.tsx   ✅
│   │   │   │   ├── CotizacionDetail.tsx   ✅
│   │   │   │   ├── CostosSummary.tsx      ✅
│   │   │   │   ├── MaterialSelector.tsx   ✅
│   │   │   │   └── index.ts               ✅
│   │   │   ├── hooks/
│   │   │   │   ├── useCotizaciones.ts     ✅
│   │   │   │   ├── useCotizacion.ts       ✅
│   │   │   │   ├── useCreateCotizacion.ts ✅
│   │   │   │   ├── usePrecios.ts          ✅
│   │   │   │   ├── useCotizacionFilters.ts ✅
│   │   │   │   └── index.ts               ✅
│   │   │   ├── types/
│   │   │   │   └── schemas.ts             ✅
│   │   │   ├── api/
│   │   │   │   ├── cotizaciones.api.ts    ✅
│   │   │   │   └── precios.api.ts         ✅
│   │   │   └── pages/
│   │   │       ├── CotizacionesPage.tsx   ✅
│   │   │       ├── NuevaCotizacionPage.tsx ✅
│   │   │       ├── CotizacionDetailPage.tsx ✅
│   │   │       └── index.ts               ✅
│   │   └── precios/               (estructura creada)
│   ├── lib/
│   │   ├── api/
│   │   │   └── client.ts          ✅ Axios con interceptors
│   │   ├── utils/
│   │   │   ├── utils.ts           ✅ cn() de shadcn
│   │   │   └── format.ts          ✅ formatCurrency, formatDate
│   │   └── constants/
│   │       └── index.ts           ✅ Constantes globales
│   ├── hooks/
│   │   └── useDebounce.ts         ✅
│   ├── types/
│   │   └── index.ts               ✅ Tipos completos
│   ├── pages/
│   │   ├── HomePage.tsx           ✅
│   │   └── NotFoundPage.tsx       ✅
│   ├── App.tsx                    ✅ Routing completo
│   ├── main.tsx
│   └── index.css                  (con tema personalizado)
├── docs/                          # Documentación completa
│   ├── 00-plan-implementacion.md
│   ├── 01-setup-inicial.md
│   ├── 02-arquitectura.md
│   ├── 03-features-y-componentes.md
│   └── 06-roadmap.md
├── .env.example                   ✅
├── .env.local                     ✅
├── components.json                ✅ Config shadcn
├── tailwind.config.js             ✅
├── postcss.config.js              ✅
├── tsconfig.json                  ✅
├── vite.config.ts                 ✅
└── package.json                   ✅
```

## 🚀 Comandos Disponibles

```bash
# Desarrollo con hot reload
npm run dev

# Build para producción
npm run build

# Preview del build
npm run preview

# Type checking
npm run type-check
```

## 🔗 Conexión con Backend

El frontend consume la API REST del backend:
- **Desarrollo:** http://localhost:8080/api/v1
- **Configuración:** Variable `VITE_API_URL` en `.env.local`

## 🎨 Tema Personalizado

Aplicado desde tweakcn.com con:
- **Fuentes:** Montserrat (sans), Source Serif 4 (serif), JetBrains Mono (mono)
- **Colores:** Paleta profesional con primary en teal/cyan
- **Radius:** 0.375rem (6px)
- **Dark mode:** Configurado pero no activado

## 📝 Próximos Pasos para Retomar

1. **FASE 4 - Módulo Precios:**
   - Página de solo lectura con Tabs por categoría
   - Componentes de tabla por tipo de precio

3. **Referencia de Documentación:**
   - Plan general: `docs/00-plan-implementacion.md`
   - Arquitectura: `docs/02-arquitectura.md`
   - Features: `docs/03-features-y-componentes.md`
   - Roadmap completo: `docs/06-roadmap.md`
   - Estado actual: `ESTADO-ACTUAL.md`

## 💡 Notas Importantes

- **Tailwind v4:** Se usa `@tailwindcss/postcss` en lugar de `tailwindcss` como plugin
- **Tema personalizado:** Ya aplicado, no reinicializar shadcn
- **Arquitectura:** Feature-based, cada módulo es independiente
- **Path alias:** Usar `@/` para imports desde `src/`
- **API Client:** Ya configurado en `lib/api/client.ts` con interceptors
- **Tipos:** Todos definidos en `types/index.ts`

## 📄 Licencia

MIT
