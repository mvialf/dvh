# Plan de Implementación - Frontend DVHpro

## 🎯 Visión del Proyecto

Crear una interfaz web moderna, intuitiva y responsive para el sistema de cotizaciones DVH que permita a los usuarios gestionar clientes y crear cotizaciones con cálculo automático de costos.

---

## 🎨 Principios de Diseño

### 1. **User-Centric (Centrado en el Usuario)**
- Flujos simples e intuitivos
- Feedback inmediato de acciones
- Mensajes de error claros y accionables
- Loading states en todas las operaciones asíncronas

### 2. **Professional & Clean**
- Diseño minimalista enfocado en funcionalidad
- Paleta de colores profesional (Zinc/Gray)
- Tipografía legible (Inter)
- Espaciado consistente

### 3. **Responsive First**
- Mobile-first approach
- Adaptable a tablets y desktop
- Touch-friendly en móviles

### 4. **Performance**
- Code splitting por rutas
- Lazy loading de componentes pesados
- Optimización de imágenes
- Caché de datos de API cuando sea apropiado

---

## 🏗️ Arquitectura de Alto Nivel

### **Patrón: Feature-based Architecture**

```
src/
├── features/              # Módulos por feature
│   ├── clientes/
│   │   ├── components/    # Componentes específicos del feature
│   │   ├── hooks/         # Custom hooks del feature
│   │   ├── types/         # Tipos TypeScript
│   │   ├── api/           # Llamadas API específicas
│   │   └── pages/         # Páginas del feature
│   └── cotizaciones/
│       └── (misma estructura)
├── components/            # Componentes compartidos
│   ├── ui/                # shadcn components
│   └── shared/            # Componentes custom compartidos
├── lib/                   # Utilidades y configuración
│   ├── api/               # Cliente HTTP (Axios)
│   ├── utils/             # Funciones helper
│   └── constants/         # Constantes
├── hooks/                 # Custom hooks globales
├── types/                 # Tipos compartidos
├── pages/                 # Páginas/vistas principales
└── App.tsx
```

**¿Por qué Feature-based?**
- ✅ Escalabilidad: Fácil agregar nuevos módulos
- ✅ Mantenibilidad: Todo relacionado está junto
- ✅ Colocación: Reduce imports profundos
- ✅ Aislamiento: Features independientes entre sí

---

## 📦 Stack Tecnológico Justificado

| Tecnología | ¿Por qué? |
|------------|-----------|
| **React 18** | Framework probado, gran ecosistema, hooks modernos |
| **TypeScript** | Type safety, mejor DX, menos bugs en producción |
| **Vite** | Build ultra-rápido, HMR instantáneo, mejor que CRA |
| **shadcn/ui** | Componentes accesibles, customizables, sin dependencias pesadas |
| **Tailwind CSS** | Utility-first, rápido para prototipar, consistente |
| **React Router v6** | Routing estándar de React, soporte para lazy loading |
| **Axios** | Cliente HTTP robusto, interceptors, mejor manejo de errores que fetch |
| **React Hook Form** | Performance (menos re-renders), fácil validación |
| **Zod** | Validación type-safe, integración perfecta con RHF |
| **Zustand** | State management simple, menos boilerplate que Redux |

---

## 🎯 Objetivos del MVP

### **Funcionales:**
1. ✅ Gestión completa de clientes (CRUD)
2. ✅ Creación de cotizaciones con wizard paso a paso
3. ✅ Visualización de cotizaciones con detalles completos
4. ✅ Listado de precios de materiales
5. ✅ Búsqueda y filtrado de clientes y cotizaciones

### **No Funcionales:**
1. ✅ Tiempo de carga inicial < 3 segundos
2. ✅ Responsive en móvil, tablet y desktop
3. ✅ Accesibilidad básica (keyboard navigation, ARIA)
4. ✅ Manejo de errores robusto
5. ✅ Loading states en todas las operaciones

### **Fuera del Alcance del MVP:**
- ❌ Autenticación (usar el backend sin auth)
- ❌ Exportación a PDF
- ❌ Envío por email/WhatsApp
- ❌ Dashboard con gráficas
- ❌ Temas dark/light
- ❌ Internacionalización (solo español)

---

## 📱 User Flows Principales

### **1. Flujo: Crear Cliente Nuevo**
```
Usuario → Click "Nuevo Cliente"
       → Formulario (nombre, email, teléfono, empresa)
       → Validación en tiempo real
       → Click "Guardar"
       → POST a API
       → Success: Redirigir a lista de clientes
       → Error: Mostrar mensaje, mantener formulario
```

### **2. Flujo: Crear Cotización (Wizard)**
```
Usuario → Click "Nueva Cotización"

Paso 1: Seleccionar Cliente
       → Buscar/seleccionar cliente existente
       → O crear cliente nuevo (inline)
       → Siguiente →

Paso 2: Especificar Dimensiones
       → Ingresar ancho y alto en mm
       → Validación (min/max)
       → Ver preview de área y perímetro calculados
       → Siguiente →

Paso 3: Seleccionar Materiales
       → Vidrio 1 (dropdown con precios activos)
       → Vidrio 2 (dropdown con precios activos)
       → Separador (dropdown)
       → Pulido (dropdown)
       → Sello primario (dropdown)
       → Sello secundario (dropdown)
       → Siguiente →

Paso 4: Resumen y Confirmación
       → Ver resumen completo:
         * Cliente
         * Dimensiones
         * Materiales seleccionados
         * Desglose de costos
         * Costo total
       → Campo de notas (opcional)
       → Click "Crear Cotización"
       → POST a API
       → Success: Redirigir a detalle de cotización
       → Error: Mostrar mensaje
```

### **3. Flujo: Ver Cotizaciones**
```
Usuario → Lista de cotizaciones
       → Filtros: por cliente, por estado, por fecha
       → Tabla con: número, cliente, fecha, total, estado
       → Click en una fila → Ver detalle completo
       → Acciones: Editar estado (borrador→enviada→aprobada/rechazada)
```

---

## 🧩 Módulos Principales

### **Módulo 1: Clientes**
**Componentes:**
- `ClientesList` - Tabla con búsqueda y paginación
- `ClienteForm` - Formulario crear/editar
- `ClienteCard` - Card individual con info
- `ClienteDeleteDialog` - Confirmación de eliminación

**Hooks:**
- `useClientes()` - Fetch lista de clientes
- `useCliente(id)` - Fetch cliente específico
- `useCreateCliente()` - Mutation para crear
- `useUpdateCliente()` - Mutation para actualizar

**Páginas:**
- `/clientes` - Lista
- `/clientes/nuevo` - Crear
- `/clientes/:id` - Detalle
- `/clientes/:id/editar` - Editar

---

### **Módulo 2: Cotizaciones**
**Componentes:**
- `CotizacionesList` - Tabla con filtros
- `CotizacionWizard` - Wizard multi-paso
- `CotizacionDetail` - Vista detallada
- `CostosSummary` - Resumen de costos
- `MaterialSelector` - Selector de materiales

**Hooks:**
- `useCotizaciones(filters)` - Fetch lista con filtros
- `useCotizacion(id)` - Fetch cotización específica
- `useCreateCotizacion()` - Mutation para crear
- `usePrecios()` - Fetch precios de materiales

**Páginas:**
- `/cotizaciones` - Lista
- `/cotizaciones/nueva` - Wizard crear
- `/cotizaciones/:id` - Detalle

---

### **Módulo 3: Precios (Solo Lectura)**
**Componentes:**
- `PreciosTable` - Tabla de precios activos por categoría

**Hooks:**
- `useVidrios()` - Fetch vidrios activos
- `useSeparadores()` - Fetch separadores activos
- `usePulidos()` - Fetch pulidos activos
- `useSellos()` - Fetch sellos activos

**Páginas:**
- `/precios` - Vista de todos los precios

---

## 🔄 Gestión de Estado

### **Estado Local (useState)**
- Estados de UI (modales, dropdowns)
- Form state (manejado por React Hook Form)
- Loading states temporales

### **Estado del Servidor (React Query - Opcional)**
Si decides usar React Query (recomendado):
- Cache automático de datos de API
- Invalidación de cache
- Retry automático
- Estados de loading/error unificados

**Alternativa sin React Query:**
- Custom hooks con useState + useEffect
- Manejo manual de cache con Zustand

### **Estado Global (Zustand - Solo si necesario)**
Usar solo para:
- Usuario autenticado (futuro)
- Preferencias de UI (futuro)
- Toast notifications (global)

**NO usar para:**
- Datos de clientes/cotizaciones (esto viene de API)
- Form state (React Hook Form)

---

## 🎨 Sistema de Diseño

### **Colores**
```css
/* Base: Zinc (profesional, neutral) */
--background: 0 0% 100%;
--foreground: 240 10% 3.9%;
--primary: 240 5.9% 10%;
--secondary: 240 4.8% 95.9%;
--muted: 240 4.8% 95.9%;
--accent: 240 4.8% 95.9%;
--destructive: 0 84.2% 60.2%;
--border: 240 5.9% 90%;
--success: 142 76% 36%;
```

### **Tipografía**
- **Font:** Inter (sistema de shadcn/ui)
- **Headings:** font-semibold
- **Body:** font-normal
- **Mono:** font-mono (para números, códigos)

### **Espaciado**
- Usar clases de Tailwind (múltiplos de 4px)
- Contenedores: `max-w-7xl mx-auto px-4`
- Cards: `p-6`
- Forms: `space-y-4`

### **Componentes Base (shadcn/ui)**
- Button
- Input
- Label
- Card
- Table
- Dialog
- Select
- Form
- Toast
- Separator
- Tabs

---

## ⚡ Performance y Optimizaciones

### **Code Splitting**
```tsx
// Lazy load de páginas
const ClientesPage = lazy(() => import('./pages/ClientesPage'));
const CotizacionesPage = lazy(() => import('./pages/CotizacionesPage'));
```

### **Memoización**
- `useMemo` para cálculos costosos
- `useCallback` para funciones pasadas a componentes hijos
- `React.memo` para componentes puros que re-renderizan frecuentemente

### **Optimización de Imágenes**
- Usar formatos modernos (WebP)
- Lazy loading de imágenes
- Placeholder mientras carga

### **Bundle Size**
- Tree-shaking automático (Vite)
- Importar solo lo necesario de librerías
- Evitar librerías pesadas (moment.js → date-fns)

---

## 🧪 Testing Strategy (Post-MVP)

### **Unit Tests**
- Funciones helper (utils)
- Custom hooks
- Componentes con lógica compleja

### **Integration Tests**
- Flujos completos (crear cliente, crear cotización)
- Integración con API (mocked)

### **E2E Tests**
- Happy paths principales
- Flujos críticos del negocio

**Herramientas:**
- Vitest (unit tests)
- Testing Library (component tests)
- Playwright (e2e)

---

## 🚀 Deployment (Futuro)

### **Opciones Recomendadas:**
1. **Vercel** - Deployment automático desde Git, CDN global, gratis para hobby
2. **Netlify** - Similar a Vercel, buena experiencia
3. **Cloudflare Pages** - Muy rápido, edge network

### **Build Process:**
```bash
npm run build
# Genera: dist/
# Deployar contenido de dist/ a hosting
```

### **Variables de Entorno:**
```
VITE_API_URL=https://api.dvhpro.com/api/v1
```

---

## 📊 Métricas de Éxito del MVP

### **Funcionales:**
- ✅ Usuarios pueden crear y editar clientes
- ✅ Usuarios pueden crear cotizaciones completas
- ✅ Cálculos de costos son precisos (match con backend)
- ✅ Búsqueda y filtros funcionan correctamente

### **UX:**
- ✅ Tiempo para crear cotización < 2 minutos
- ✅ Formularios tienen validación en tiempo real
- ✅ Todos los errores tienen mensajes claros
- ✅ Loading states visibles en todas las operaciones

### **Técnicas:**
- ✅ Core Web Vitals en verde (LCP < 2.5s, FID < 100ms, CLS < 0.1)
- ✅ Bundle size inicial < 200KB (gzipped)
- ✅ Zero errores no manejados en consola
- ✅ Funciona en Chrome, Firefox, Safari

---

## 🔮 Roadmap Post-MVP

### **Fase 2: Mejoras UX**
- Exportar cotización a PDF
- Duplicar cotización existente
- Plantillas de cotización
- Historial de cambios

### **Fase 3: Autenticación**
- Login con Supabase Auth
- Roles (admin, vendedor)
- Permisos por feature

### **Fase 4: Features Avanzadas**
- Dashboard con métricas
- Reportes y analytics
- Notificaciones en tiempo real
- Integración WhatsApp/Email

### **Fase 5: Mobile App (Opcional)**
- React Native
- Misma API backend
- Funcionalidad offline

---

## ✅ Criterios de Aceptación del MVP

### **Debe cumplir:**
1. Todas las páginas principales implementadas (clientes, cotizaciones, precios)
2. CRUD de clientes funcional con validaciones
3. Wizard de cotización completo y funcional
4. Integración con API backend exitosa
5. Responsive en móvil, tablet y desktop
6. Manejo de errores en todas las llamadas API
7. Loading states en todas las operaciones asíncronas
8. Formularios con validación en tiempo real
9. Navegación fluida entre páginas
10. Código limpio y bien organizado siguiendo arquitectura definida

### **No es necesario:**
- Tests (implementar en Fase 2)
- Autenticación (implementar en Fase 3)
- PDF export (implementar en Fase 2)
- Dashboard (implementar en Fase 4)

---

## 🎓 Principios de Desarrollo

### **KISS (Keep It Simple, Stupid)**
- No sobre-ingenierizar
- Código claro sobre código "clever"
- Si no lo necesitas ahora, no lo agregues

### **DRY (Don't Repeat Yourself)**
- Extraer componentes reutilizables
- Custom hooks para lógica compartida
- Funciones helper para operaciones comunes

### **SOLID (Aplicado a React)**
- **S**: Un componente, una responsabilidad
- **O**: Componentes abiertos a extensión (props), cerrados a modificación
- **L**: Componentes hijos intercambiables
- **I**: Props específicas, no "god props"
- **D**: Depender de abstracciones (hooks), no implementaciones

---

## 📝 Próximos Pasos

1. ✅ Leer este documento completo
2. → Leer [01-setup-inicial.md](01-setup-inicial.md)
3. → Leer [02-arquitectura.md](02-arquitectura.md)
4. → Comenzar implementación siguiendo [06-roadmap.md](06-roadmap.md)

---

**¿Listo para empezar?** → Continúa con [Setup Inicial](01-setup-inicial.md)
