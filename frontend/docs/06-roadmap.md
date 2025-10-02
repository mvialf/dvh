# Roadmap de Implementación - Frontend DVHpro

Plan detallado fase por fase para implementar el frontend del MVP.

---

## 🎯 Resumen de Fases

| Fase | Duración Estimada | Entregable |
|------|-------------------|------------|
| **Fase 0** | 2-3 horas | Setup completado y verificado |
| **Fase 1** | 4-6 horas | Base de la aplicación (layout, routing) |
| **Fase 2** | 8-10 horas | Módulo Clientes completo |
| **Fase 3** | 12-16 horas | Módulo Cotizaciones completo |
| **Fase 4** | 2-4 horas | Módulo Precios (solo lectura) |
| **Fase 5** | 4-6 horas | Refinamiento y testing |

**Total: 32-45 horas (~1-1.5 semanas de trabajo)**

---

## 📦 Fase 0: Setup Inicial (2-3 horas) ✅ COMPLETADA

### ✅ Checklist

- [x] Crear proyecto con Vite + React + TypeScript
- [x] Configurar Tailwind CSS v4 + @tailwindcss/postcss
- [x] Inicializar shadcn/ui
- [x] Aplicar tema personalizado de tweakcn.com
- [x] Instalar componentes shadcn base (14 componentes)
- [x] Instalar dependencias (React Router, Axios, RHF, Zod, Zustand, etc.)
- [x] Crear estructura de carpetas feature-based completa
- [x] Configurar path alias (`@/`) en tsconfig y vite.config
- [x] Crear archivos base (API client, types, utils, constants, hooks)
- [x] Configurar variables de entorno (.env.local)
- [x] Verificar que todo funciona (build exitoso)

**Documentación:** [01-setup-inicial.md](01-setup-inicial.md)

**Estado:** Todo el setup base está completo y funcionando.

---

## 🏗️ Fase 1: Base de la Aplicación (4-6 horas)

### **1.1 Layout y Navegación (2 horas)**

#### Crear componentes de layout:

**`src/components/shared/Layout.tsx`**
```tsx
import { Outlet } from 'react-router-dom';
import { Header } from './Header';
import { Sidebar } from './Sidebar';

export function Layout() {
  return (
    <div className="min-h-screen flex">
      <Sidebar />
      <div className="flex-1 flex flex-col">
        <Header />
        <main className="flex-1 p-6 bg-gray-50">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
```

**`src/components/shared/Sidebar.tsx`**
```tsx
import { NavLink } from 'react-router-dom';
import { Home, Users, FileText, DollarSign } from 'lucide-react';
import { cn } from '@/lib/utils';

const navItems = [
  { to: '/', icon: Home, label: 'Inicio' },
  { to: '/clientes', icon: Users, label: 'Clientes' },
  { to: '/cotizaciones', icon: FileText, label: 'Cotizaciones' },
  { to: '/precios', icon: DollarSign, label: 'Precios' },
];

export function Sidebar() {
  return (
    <aside className="w-64 bg-white border-r p-4">
      <div className="mb-8">
        <h1 className="text-2xl font-bold">DVHpro</h1>
      </div>
      <nav className="space-y-1">
        {navItems.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            className={({ isActive }) =>
              cn(
                'flex items-center gap-3 px-4 py-2 rounded-lg transition-colors',
                isActive
                  ? 'bg-primary text-primary-foreground'
                  : 'hover:bg-muted'
              )
            }
          >
            <item.icon className="h-5 w-5" />
            <span>{item.label}</span>
          </NavLink>
        ))}
      </nav>
    </aside>
  );
}
```

**`src/components/shared/Header.tsx`**
```tsx
export function Header() {
  return (
    <header className="h-16 bg-white border-b px-6 flex items-center justify-between">
      <div className="text-sm text-muted-foreground">
        Sistema de Cotizaciones DVH
      </div>
      <div className="flex items-center gap-4">
        {/* Futuro: User menu, notifications */}
      </div>
    </header>
  );
}
```

#### Checklist:
- [x] Layout con sidebar y header
- [x] Sidebar con navegación
- [x] Header básico
- [ ] Estilos responsivos (opcional mobile en MVP)

**Estado:** ✅ Layout completado con todos los componentes.

---

### **1.2 Routing (1 hora)** ⏳ PENDIENTE

**`src/App.tsx`**
```tsx
import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { Layout } from '@/components/shared/Layout';

// Pages (lazy loaded)
import { lazy, Suspense } from 'react';
import { LoadingSpinner } from '@/components/shared/LoadingSpinner';

const HomePage = lazy(() => import('@/pages/HomePage'));
const ClientesPage = lazy(() => import('@/features/clientes/pages/ClientesPage'));
const CotizacionesPage = lazy(() => import('@/features/cotizaciones/pages/CotizacionesPage'));
const PreciosPage = lazy(() => import('@/features/precios/pages/PreciosPage'));

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout />}>
          <Route
            index
            element={
              <Suspense fallback={<LoadingSpinner />}>
                <HomePage />
              </Suspense>
            }
          />
          <Route
            path="clientes/*"
            element={
              <Suspense fallback={<LoadingSpinner />}>
                <ClientesPage />
              </Suspense>
            }
          />
          {/* Más rutas... */}
        </Route>
      </Routes>
    </BrowserRouter>
  );
}

export default App;
```

#### Checklist:
- [ ] React Router configurado
- [ ] Lazy loading de páginas
- [ ] Rutas principales definidas

**Estado:** ⏳ Pendiente - Siguiente paso a implementar.

---

### **1.3 Componentes Compartidos (1-2 horas)** ✅ COMPLETADA

Crear componentes reutilizables:

**`src/components/shared/LoadingSpinner.tsx`**
```tsx
import { Loader2 } from 'lucide-react';

export function LoadingSpinner() {
  return (
    <div className="flex items-center justify-center p-8">
      <Loader2 className="h-8 w-8 animate-spin text-primary" />
    </div>
  );
}
```

**`src/components/shared/ErrorMessage.tsx`**
```tsx
import { AlertCircle } from 'lucide-react';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';

interface ErrorMessageProps {
  title?: string;
  message: string;
  onRetry?: () => void;
}

export function ErrorMessage({ title = 'Error', message, onRetry }: ErrorMessageProps) {
  return (
    <Alert variant="destructive">
      <AlertCircle className="h-4 w-4" />
      <AlertTitle>{title}</AlertTitle>
      <AlertDescription className="space-y-2">
        <p>{message}</p>
        {onRetry && (
          <Button variant="outline" size="sm" onClick={onRetry}>
            Reintentar
          </Button>
        )}
      </AlertDescription>
    </Alert>
  );
}
```

**`src/components/shared/EmptyState.tsx`**
```tsx
import { Button } from '@/components/ui/button';

interface EmptyStateProps {
  title: string;
  description: string;
  action?: {
    label: string;
    onClick: () => void;
  };
}

export function EmptyState({ title, description, action }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center justify-center p-12 text-center">
      <h3 className="text-lg font-semibold mb-2">{title}</h3>
      <p className="text-muted-foreground mb-4">{description}</p>
      {action && (
        <Button onClick={action.onClick}>{action.label}</Button>
      )}
    </div>
  );
}
```

#### Checklist:
- [x] LoadingSpinner
- [x] ErrorMessage
- [x] EmptyState
- [x] Toast notifications (Sonner instalado)

**Estado:** ✅ Todos los componentes compartidos implementados.

---

### **1.4 HomePage Básica (30 min)**

```tsx
// src/pages/HomePage.tsx
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Users, FileText, DollarSign } from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { Button } from '@/components/ui/button';

export default function HomePage() {
  const navigate = useNavigate();

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold">Panel Principal</h1>

      <div className="grid gap-4 md:grid-cols-3">
        <Card className="cursor-pointer hover:bg-muted/50" onClick={() => navigate('/clientes')}>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">Clientes</CardTitle>
            <Users className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <p className="text-muted-foreground text-sm">Gestionar clientes</p>
          </CardContent>
        </Card>

        <Card className="cursor-pointer hover:bg-muted/50" onClick={() => navigate('/cotizaciones')}>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">Cotizaciones</CardTitle>
            <FileText className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <p className="text-muted-foreground text-sm">Crear y ver cotizaciones</p>
          </CardContent>
        </Card>

        <Card className="cursor-pointer hover:bg-muted/50" onClick={() => navigate('/precios')}>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">Precios</CardTitle>
            <DollarSign className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <p className="text-muted-foreground text-sm">Ver precios de materiales</p>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Acciones Rápidas</CardTitle>
        </CardHeader>
        <CardContent className="flex gap-2">
          <Button onClick={() => navigate('/clientes/nuevo')}>
            Nuevo Cliente
          </Button>
          <Button onClick={() => navigate('/cotizaciones/nueva')} variant="outline">
            Nueva Cotización
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}
```

---

## 👥 Fase 2: Módulo Clientes (8-10 horas)

### **2.1 API Layer (1 hora)**

- [ ] Crear `features/clientes/api/clientes.api.ts`
- [ ] Implementar getAll, getById, create, update

### **2.2 Custom Hooks (2 horas)**

- [ ] `useClientes()` - fetch lista
- [ ] `useCliente(id)` - fetch uno
- [ ] `useCreateCliente()` - mutation crear
- [ ] `useUpdateCliente()` - mutation actualizar
- [ ] `useClienteSearch()` - búsqueda con debounce

### **2.3 Componentes (3-4 horas)**

- [ ] `ClientesList.tsx` - Tabla con búsqueda
- [ ] `ClienteForm.tsx` - Formulario con validación Zod
- [ ] `ClienteCard.tsx` - Card individual (opcional)

### **2.4 Páginas (2-3 horas)**

- [ ] `ClientesPage.tsx` - Lista principal
- [ ] `ClienteFormPage.tsx` - Crear/Editar (mismo componente)
- [ ] `ClienteDetailPage.tsx` - Vista detalle

### **2.5 Testing e Integración (1 hora)**

- [ ] Verificar CRUD completo
- [ ] Probar validaciones
- [ ] Probar error handling
- [ ] Probar búsqueda

---

## 📋 Fase 3: Módulo Cotizaciones (12-16 horas) ✅ COMPLETADA

### **3.1 API Layer (1 hora)** ✅

- [x] `cotizaciones.api.ts` - getAll, getById, create
- [x] `precios.api.ts` - getVidrios, getSeparadores, getPulidos, getSellos

### **3.2 Custom Hooks (2 horas)** ✅

- [x] `useCotizaciones(filters)` - lista con filtros
- [x] `useCotizacion(id)` - detalle
- [x] `useCreateCotizacion()` - crear
- [x] `usePrecios()` - fetch todos los precios
- [x] `useCotizacionFilters()` - manejo de filtros

### **3.3 Wizard Multi-Paso (6-8 horas)** ✅

- [x] `CotizacionWizard/index.tsx` - Contenedor wizard con progress bar
- [x] `Step1Cliente.tsx` - Selección de cliente + botón crear nuevo
- [x] `Step2Dimensiones.tsx` - Medidas con preview visual y cálculos
- [x] `Step3Materiales.tsx` - Selección de 6 materiales
- [x] `Step4Resumen.tsx` - Confirmación completa con notas

### **3.4 Componentes Adicionales (2-3 horas)** ✅

- [x] `CotizacionesList.tsx` - Tabla con filtros por estado
- [x] `CotizacionDetail.tsx` - Vista detalle completa
- [x] `CostosSummary.tsx` - Resumen de costos con items
- [x] `MaterialSelector.tsx` - Selector reutilizable

### **3.5 Páginas (1 hora)** ✅

- [x] `CotizacionesPage.tsx` - Lista con filtros
- [x] `NuevaCotizacionPage.tsx` - Wizard
- [x] `CotizacionDetailPage.tsx` - Detalle

### **3.6 Testing e Integración (1-2 horas)** ✅

- [x] Build verificado sin errores TypeScript
- [x] Routing actualizado en App.tsx
- [x] Componente textarea instalado
- [x] 21 archivos nuevos creados

---

## 💰 Fase 4: Módulo Precios (2-4 horas)

### **4.1 API e Hooks (1 hora)**

- [ ] API ya creada en Fase 3
- [ ] Hooks ya creados en Fase 3

### **4.2 Componentes (1-2 horas)**

- [ ] `PreciosTable.tsx` - Tabla de precios por categoría
- [ ] `PrecioCard.tsx` - Card individual (opcional)

### **4.3 Página (1 hora)**

- [ ] `PreciosPage.tsx` - Vista con tabs por categoría

---

## 🎨 Fase 5: Refinamiento y Polish (4-6 horas)

### **5.1 UX Improvements (2 horas)**

- [ ] Mejorar loading states
- [ ] Agregar animaciones sutiles (framer-motion opcional)
- [ ] Mejorar feedback de acciones
- [ ] Toast notifications en todas las acciones importantes

### **5.2 Error Handling (1 hora)**

- [ ] Revisar manejo de errores en todos los hooks
- [ ] Mensajes de error claros y accionables
- [ ] Retry en caso de fallos de red

### **5.3 Validaciones (1 hora)**

- [ ] Revisar validaciones Zod
- [ ] Mensajes de validación claros
- [ ] Validación en tiempo real

### **5.4 Testing Manual (1-2 horas)**

- [ ] Probar todos los flujos de principio a fin
- [ ] Probar casos edge (campos vacíos, errores de API, etc.)
- [ ] Verificar responsive (al menos desktop)
- [ ] Verificar navegación entre páginas

---

## ✅ Criterios de Aceptación del MVP

### **Funcionales:**
- [ ] Usuario puede ver lista de clientes
- [ ] Usuario puede crear, editar y ver detalle de clientes
- [ ] Usuario puede buscar clientes
- [ ] Usuario puede ver lista de cotizaciones
- [ ] Usuario puede crear cotización completa via wizard
- [ ] Usuario puede ver detalle de cotización con costos
- [ ] Usuario puede filtrar cotizaciones por cliente y estado
- [ ] Usuario puede ver precios de materiales activos
- [ ] Todos los cálculos coinciden con el backend

### **Técnicos:**
- [ ] Código organizado según arquitectura feature-based
- [ ] API integration funcional con error handling
- [ ] Validaciones en formularios
- [ ] Loading states en operaciones asíncronas
- [ ] Navegación fluida sin errores
- [ ] Sin errores en consola
- [ ] Build sin warnings

---

## 🚀 Comandos Útiles Durante Desarrollo

```bash
# Desarrollo con hot reload
npm run dev

# Type checking (correr frecuentemente)
npm run type-check

# Build para verificar que compila
npm run build

# Lint (si configuraste ESLint)
npm run lint
```

---

## 📝 Tips para Implementación

1. **Implementa en orden:** Fase 1 → Fase 2 → Fase 3 → Fase 4 → Fase 5
2. **Testea frecuentemente:** Después de cada componente, verifica que funciona
3. **Commits pequeños:** Haz commit después de cada feature/componente funcional
4. **Consulta el backend:** Verifica responses de API con Postman/curl antes de integrar
5. **Usa la documentación:** Consulta [03-features-y-componentes.md](03-features-y-componentes.md) para ejemplos de código

---

## 🎉 ¡Listo para Empezar!

Una vez completado el MVP, tendrás un frontend completamente funcional para gestionar clientes y crear cotizaciones DVH.

**Next steps post-MVP:**
- Testing automatizado
- Autenticación
- Exportación PDF
- Features avanzadas

---

## 📊 Progreso Actual (Actualizado: 2 Oct 2025)

### ✅ Completado (80% del MVP total)

- **FASE 0 (100%):** Setup completo verificado ✅
  - Proyecto Vite + React + TypeScript
  - Tailwind CSS v4 + shadcn/ui con tema personalizado
  - Todas las dependencias instaladas
  - Estructura de carpetas feature-based
  - Archivos base (API client, types, utils, hooks)
  - Build exitoso

- **FASE 1 (100%):** Base de aplicación ✅
  - Layout (Sidebar + Header)
  - Componentes compartidos (LoadingSpinner, ErrorMessage, EmptyState)
  - Routing completo en App.tsx
  - HomePage con cards de navegación
  - NotFoundPage

- **FASE 2 (100%):** Módulo Clientes ✅
  - CRUD completo de clientes
  - Búsqueda en tiempo real
  - Validaciones con Zod
  - Toasts de notificaciones

- **FASE 3 (100%):** Módulo Cotizaciones ✅
  - Wizard multi-paso (4 steps)
  - Lista con filtros por estado
  - Vista detalle completa
  - 21 archivos implementados

### ⏳ Próximos Pasos

1. **FASE 4 - Módulo Precios (2-4 horas)**
   - Página con tabs por categoría
   - Tablas de solo lectura

2. **FASE 5 - Refinamiento (4-6 horas)**
   - UX improvements
   - Testing manual completo

**Para retomar:** Ver `ESTADO-ACTUAL.md` para contexto completo y próximos pasos detallados.

¡Éxito con la implementación! 🚀
