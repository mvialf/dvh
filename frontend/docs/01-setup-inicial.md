# Setup Inicial - Frontend DVHpro

Guía paso a paso para configurar el proyecto frontend desde cero.

---

## 📋 Pre-requisitos

Antes de empezar, asegúrate de tener instalado:

```bash
# Node.js 18+ (LTS recomendado)
node --version  # Debe mostrar v18.x.x o superior

# npm 9+ (viene con Node.js)
npm --version   # Debe mostrar 9.x.x o superior
```

Si no tienes Node.js instalado: https://nodejs.org/

---

## 🚀 Paso 1: Crear Proyecto con Vite

```bash
# Navegar a la raíz del monorepo
cd ~/ProyectosProgramas/DVHpro

# Eliminar carpeta frontend/ si existe (solo contiene docs)
rm -rf frontend/

# Crear proyecto con Vite + React + TypeScript
npm create vite@latest frontend -- --template react-ts

# Entrar al directorio
cd frontend

# Instalar dependencias base
npm install
```

**Verificar que funciona:**
```bash
npm run dev
```

Deberías ver: `Local: http://localhost:5173/`

---

## 🎨 Paso 2: Setup Tailwind CSS

```bash
# Instalar Tailwind y sus dependencias
npm install -D tailwindcss postcss autoprefixer

# Generar archivos de configuración
npx tailwindcss init -p
```

**Editar `tailwind.config.js`:**
```javascript
/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {},
  },
  plugins: [],
}
```

**Editar `src/index.css`:**
```css
@tailwind base;
@tailwind components;
@tailwind utilities;
```

**Eliminar `src/App.css`** (ya no es necesario):
```bash
rm src/App.css
```

**Actualizar `src/App.tsx`** para quitar el import de App.css.

---

## 🧩 Paso 3: Setup shadcn/ui

```bash
# Instalar shadcn/ui CLI
npx shadcn@latest init
```

**Responder a las preguntas:**
```
✔ Preflight checks.
✔ Verifying framework. Found Vite.
✔ Validating Tailwind CSS.
✔ Validating import alias.

✔ Which style would you like to use? › Default
✔ Which color would you like to use as base color? › Zinc
✔ Do you want to use CSS variables for colors? › yes
```

Esto creará:
- `components.json` - Configuración de shadcn
- `src/lib/utils.ts` - Utilidad cn()
- `src/components/ui/` - Carpeta para componentes

**Aplicar tema personalizado (opcional):**
```bash
# Aplicar tema desde tweakcn.com
npx shadcn@latest add https://tweakcn.com/r/themes/cmdxk0peb000704l839h2e11f
```

Este comando aplicará estilos y configuración de tema personalizado. Se puede omitir si prefieres mantener el tema por defecto.

**Instalar componentes base iniciales:**
```bash
npx shadcn@latest add button
npx shadcn@latest add input
npx shadcn@latest add label
npx shadcn@latest add card
npx shadcn@latest add form
npx shadcn@latest add table
npx shadcn@latest add dialog
npx shadcn@latest add select
npx shadcn@latest add toast
npx shadcn@latest add separator
```

---

## 📦 Paso 4: Instalar Dependencias Principales

```bash
# React Router para navegación
npm install react-router-dom

# Axios para HTTP requests
npm install axios

# React Hook Form + Zod para formularios
npm install react-hook-form @hookform/resolvers zod

# Zustand para state management (opcional)
npm install zustand

# date-fns para manejo de fechas
npm install date-fns

# Lucide React para iconos
npm install lucide-react
```

**Dependencias de desarrollo:**
```bash
npm install -D @types/node
```

---

## 📁 Paso 5: Crear Estructura de Carpetas

```bash
# Crear todas las carpetas necesarias
mkdir -p src/{components/{ui,shared},features/{clientes,cotizaciones,precios},lib/{api,utils,constants},hooks,types,pages}

# Crear subcarpetas de features
mkdir -p src/features/clientes/{components,hooks,types,api,pages}
mkdir -p src/features/cotizaciones/{components,hooks,types,api,pages}
mkdir -p src/features/precios/{components,hooks,types,api,pages}
```

**Estructura resultante:**
```
src/
├── components/
│   ├── ui/              # shadcn components (auto-generados)
│   └── shared/          # Componentes compartidos custom
├── features/
│   ├── clientes/
│   │   ├── components/
│   │   ├── hooks/
│   │   ├── types/
│   │   ├── api/
│   │   └── pages/
│   ├── cotizaciones/
│   │   └── (misma estructura)
│   └── precios/
│       └── (misma estructura)
├── lib/
│   ├── api/             # Cliente Axios, interceptors
│   ├── utils/           # Funciones helper
│   └── constants/       # Constantes
├── hooks/               # Custom hooks globales
├── types/               # Tipos TypeScript compartidos
├── pages/               # Páginas principales
├── App.tsx
├── main.tsx
└── index.css
```

---

## ⚙️ Paso 6: Configurar Path Alias

**Editar `tsconfig.json`:**
```json
{
  "compilerOptions": {
    "target": "ES2020",
    "useDefineForClassFields": true,
    "lib": ["ES2020", "DOM", "DOM.Iterable"],
    "module": "ESNext",
    "skipLibCheck": true,

    /* Bundler mode */
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "isolatedModules": true,
    "moduleDetection": "force",
    "noEmit": true,
    "jsx": "react-jsx",

    /* Linting */
    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noFallthroughCasesInSwitch": true,

    /* Path Alias */
    "baseUrl": ".",
    "paths": {
      "@/*": ["./src/*"]
    }
  },
  "include": ["src"]
}
```

**Editar `vite.config.ts`:**
```typescript
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import path from 'path'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src"),
    },
  },
})
```

---

## 🌐 Paso 7: Configurar Variables de Entorno

**Crear `.env.example`:**
```env
# API Backend
VITE_API_URL=http://localhost:8080/api/v1

# Otros
VITE_APP_NAME=DVHpro
```

**Crear `.env.local`:**
```env
VITE_API_URL=http://localhost:8080/api/v1
VITE_APP_NAME=DVHpro
```

**Agregar a `.gitignore`:**
```
# Environment
.env.local
.env.production.local
```

---

## 📝 Paso 8: Crear Archivos Base

### **`src/lib/api/client.ts`** - Cliente Axios

```typescript
import axios from 'axios';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1';

export const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Interceptor para requests (agregar auth en futuro)
apiClient.interceptors.request.use(
  (config) => {
    // Aquí irá el token en futuro
    // const token = localStorage.getItem('token');
    // if (token) {
    //   config.headers.Authorization = `Bearer ${token}`;
    // }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Interceptor para responses (manejo de errores global)
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    // Manejo de errores global
    if (error.response) {
      // Error del servidor (4xx, 5xx)
      console.error('API Error:', error.response.data);
    } else if (error.request) {
      // Request hecho pero sin respuesta
      console.error('Network Error:', error.request);
    } else {
      // Error en setup del request
      console.error('Error:', error.message);
    }
    return Promise.reject(error);
  }
);
```

### **`src/types/index.ts`** - Tipos Compartidos

```typescript
// Cliente
export interface ICliente {
  id: string;
  nombre: string;
  email: string;
  telefono: string;
  empresa: string;
  created_at: string;
  updated_at: string;
}

// Cotización
export interface ICotizacion {
  id: string;
  numero_cotizacion: string;
  cliente_id: string;
  cliente?: ICliente;
  dimensiones: IDimensiones;
  materiales: IMateriales;
  resumen_costos: IResumenCostos;
  estado: 'borrador' | 'enviada' | 'aprobada' | 'rechazada';
  notas: string;
  created_at: string;
  updated_at: string;
}

export interface IDimensiones {
  ancho_mm: number;
  alto_mm: number;
  area_m2: string;
  perimetro_ml: string;
}

export interface IMateriales {
  vidrio_1: IMaterialSeleccionado;
  vidrio_2: IMaterialSeleccionado;
  separador: IMaterialSeleccionado;
  pulido: IMaterialSeleccionado;
  sello_primario: IMaterialSeleccionado;
  sello_secundario: IMaterialSeleccionado;
}

export interface IMaterialSeleccionado {
  id: string;
  descripcion: string;
  precio: string;
}

export interface IResumenCostos {
  items: ICostoItem[];
  subtotal: string;
  total: string;
}

export interface ICostoItem {
  concepto: string;
  cantidad: string;
  unidad: string;
  precio: string;
  total: string;
}

// Precios
export interface IPrecioVidrio {
  id: string;
  tipo_vidrio: string;
  grosor_mm: string;
  precio_m2: string;
  activo: boolean;
}

export interface IPrecioSeparador {
  id: string;
  espesor_mm: string;
  color: string;
  precio_ml: string;
  activo: boolean;
}

export interface IPrecioPulido {
  id: string;
  tipo_pulido: string;
  precio_ml: string;
  activo: boolean;
}

export interface IPrecioSello {
  id: string;
  tipo_sello: 'primario' | 'secundario';
  subtipo: string;
  precio_ml: string;
  activo: boolean;
}

// API Response
export interface IApiError {
  codigo: string;
  mensaje: string;
  detalles?: any;
}
```

### **`src/lib/utils/format.ts`** - Utilidades de Formato

```typescript
/**
 * Formatea un número como moneda chilena
 */
export function formatCurrency(value: string | number): string {
  const num = typeof value === 'string' ? parseFloat(value) : value;
  return new Intl.NumberFormat('es-CL', {
    style: 'currency',
    currency: 'CLP',
  }).format(num);
}

/**
 * Formatea una fecha en formato español
 */
export function formatDate(date: string | Date): string {
  const d = typeof date === 'string' ? new Date(date) : date;
  return new Intl.DateTimeFormat('es-CL', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  }).format(d);
}

/**
 * Formatea una fecha en formato corto (dd/mm/yyyy)
 */
export function formatDateShort(date: string | Date): string {
  const d = typeof date === 'string' ? new Date(date) : date;
  return new Intl.DateTimeFormat('es-CL', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(d);
}
```

### **`src/lib/constants/index.ts`** - Constantes

```typescript
export const APP_NAME = import.meta.env.VITE_APP_NAME || 'DVHpro';

export const ESTADOS_COTIZACION = [
  { value: 'borrador', label: 'Borrador' },
  { value: 'enviada', label: 'Enviada' },
  { value: 'aprobada', label: 'Aprobada' },
  { value: 'rechazada', label: 'Rechazada' },
] as const;

export const PAGINATION_LIMITS = [10, 25, 50, 100] as const;

export const DEFAULT_PAGE_SIZE = 50;
```

---

## 🧪 Paso 9: Verificar Instalación

**Limpiar `src/App.tsx` para test:**
```tsx
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

function App() {
  return (
    <div className="min-h-screen bg-gray-50 flex items-center justify-center p-4">
      <Card className="w-full max-w-md">
        <CardHeader>
          <CardTitle>DVHpro Frontend</CardTitle>
        </CardHeader>
        <CardContent className="space-y-4">
          <p className="text-muted-foreground">
            Setup completado exitosamente ✅
          </p>
          <div className="flex gap-2">
            <Button>Botón Primario</Button>
            <Button variant="outline">Botón Outline</Button>
          </div>
          <p className="text-sm text-muted-foreground">
            API URL: {import.meta.env.VITE_API_URL}
          </p>
        </CardContent>
      </Card>
    </div>
  );
}

export default App;
```

**Ejecutar:**
```bash
npm run dev
```

Deberías ver una card con botones estilizados. Si se ve bien, ¡setup exitoso! ✅

---

## 📦 Paso 10: Scripts Útiles en `package.json`

**Agregar scripts adicionales:**
```json
{
  "scripts": {
    "dev": "vite",
    "build": "tsc && vite build",
    "preview": "vite preview",
    "lint": "eslint . --ext ts,tsx --report-unused-disable-directives --max-warnings 0",
    "type-check": "tsc --noEmit"
  }
}
```

---

## 🎉 Setup Completado

Tu proyecto frontend está listo para desarrollo. Ahora puedes:

1. ✅ Ejecutar `npm run dev` para desarrollo
2. ✅ Importar componentes con `@/` alias
3. ✅ Usar Tailwind CSS para estilos
4. ✅ Usar shadcn/ui components
5. ✅ Hacer requests a la API con Axios

---

## 📝 Checklist Final

- [ ] Node.js 18+ instalado
- [ ] Proyecto Vite creado
- [ ] Tailwind CSS configurado
- [ ] shadcn/ui inicializado
- [ ] Componentes base instalados
- [ ] Dependencias instaladas (React Router, Axios, RHF, Zod)
- [ ] Estructura de carpetas creada
- [ ] Path alias configurado (`@/`)
- [ ] Variables de entorno configuradas
- [ ] Archivos base creados (api client, types, utils)
- [ ] Test de verificación exitoso

---

## 🚀 Próximo Paso

Continúa con [02-arquitectura.md](02-arquitectura.md) para entender la arquitectura del proyecto antes de empezar a codear.
