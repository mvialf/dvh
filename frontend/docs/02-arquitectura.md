# Arquitectura del Frontend - DVHpro

Documento detallado de la arquitectura, patrones y organización del código.

---

## 🏗️ Patrón: Feature-Based Architecture

Organizamos el código por **features/módulos** en lugar de por tipo de archivo (components/, hooks/, etc.).

### **¿Por qué Feature-Based?**

❌ **Arquitectura tradicional por tipo:**
```
src/
├── components/
│   ├── ClienteForm.tsx
│   ├── ClienteCard.tsx
│   ├── CotizacionWizard.tsx
│   ├── CotizacionDetail.tsx
│   └── ...50 componentes más
├── hooks/
│   ├── useClientes.ts
│   ├── useCotizaciones.ts
│   └── ...
└── types/
    └── ...
```
**Problemas:**
- Difícil encontrar archivos relacionados
- Imports profundos (`../../../components/...`)
- Features acoplados entre sí

✅ **Feature-Based:**
```
src/
├── features/
│   ├── clientes/
│   │   ├── components/      # Solo componentes de clientes
│   │   ├── hooks/           # Solo hooks de clientes
│   │   └── types/           # Solo tipos de clientes
│   └── cotizaciones/
│       └── (todo lo de cotizaciones aquí)
└── components/
    └── shared/              # Solo componentes compartidos
```
**Beneficios:**
- Todo lo relacionado está junto
- Features independientes
- Fácil de mantener y escalar
- Imports cortos

---

## 📁 Estructura Completa Detallada

```
frontend/
├── public/                         # Assets estáticos
│   └── favicon.ico
│
├── src/
│   ├── components/
│   │   ├── ui/                     # shadcn/ui (auto-generados)
│   │   │   ├── button.tsx
│   │   │   ├── input.tsx
│   │   │   ├── card.tsx
│   │   │   └── ...
│   │   └── shared/                 # Componentes custom compartidos
│   │       ├── Layout.tsx          # Layout principal
│   │       ├── Header.tsx          # Header global
│   │       ├── Sidebar.tsx         # Sidebar de navegación
│   │       ├── LoadingSpinner.tsx  # Spinner de carga
│   │       ├── ErrorMessage.tsx    # Mensaje de error
│   │       └── EmptyState.tsx      # Estado vacío
│   │
│   ├── features/
│   │   │
│   │   ├── clientes/
│   │   │   ├── components/
│   │   │   │   ├── ClientesList.tsx       # Tabla de clientes
│   │   │   │   ├── ClienteCard.tsx        # Card individual
│   │   │   │   ├── ClienteForm.tsx        # Formulario crear/editar
│   │   │   │   └── ClienteDeleteDialog.tsx# Dialog confirmación
│   │   │   ├── hooks/
│   │   │   │   ├── useClientes.ts         # Fetch lista
│   │   │   │   ├── useCliente.ts          # Fetch uno
│   │   │   │   ├── useCreateCliente.ts    # Mutation crear
│   │   │   │   ├── useUpdateCliente.ts    # Mutation actualizar
│   │   │   │   └── useDeleteCliente.ts    # Mutation eliminar
│   │   │   ├── types/
│   │   │   │   └── index.ts               # Tipos específicos
│   │   │   ├── api/
│   │   │   │   └── clientes.api.ts        # Llamadas API
│   │   │   └── pages/
│   │   │       ├── ClientesPage.tsx       # Lista principal
│   │   │       ├── ClienteDetailPage.tsx  # Detalle
│   │   │       └── ClienteFormPage.tsx    # Crear/Editar
│   │   │
│   │   ├── cotizaciones/
│   │   │   ├── components/
│   │   │   │   ├── CotizacionesList.tsx   # Tabla con filtros
│   │   │   │   ├── CotizacionCard.tsx     # Card individual
│   │   │   │   ├── CotizacionWizard/      # Wizard multi-paso
│   │   │   │   │   ├── index.tsx
│   │   │   │   │   ├── Step1Cliente.tsx
│   │   │   │   │   ├── Step2Dimensiones.tsx
│   │   │   │   │   ├── Step3Materiales.tsx
│   │   │   │   │   └── Step4Resumen.tsx
│   │   │   │   ├── CotizacionDetail.tsx   # Vista detalle
│   │   │   │   ├── CostosSummary.tsx      # Resumen costos
│   │   │   │   └── MaterialSelector.tsx   # Selector materiales
│   │   │   ├── hooks/
│   │   │   │   ├── useCotizaciones.ts     # Fetch lista con filtros
│   │   │   │   ├── useCotizacion.ts       # Fetch una
│   │   │   │   ├── useCreateCotizacion.ts # Mutation crear
│   │   │   │   └── usePrecios.ts          # Fetch precios materiales
│   │   │   ├── types/
│   │   │   │   └── index.ts
│   │   │   ├── api/
│   │   │   │   └── cotizaciones.api.ts
│   │   │   └── pages/
│   │   │       ├── CotizacionesPage.tsx   # Lista
│   │   │       ├── NuevaCotizacionPage.tsx# Wizard
│   │   │       └── CotizacionDetailPage.tsx# Detalle
│   │   │
│   │   └── precios/
│   │       ├── components/
│   │       │   ├── PreciosTable.tsx       # Tabla precios
│   │       │   └── PrecioCard.tsx         # Card individual
│   │       ├── hooks/
│   │       │   ├── useVidrios.ts
│   │       │   ├── useSeparadores.ts
│   │       │   ├── usePulidos.ts
│   │       │   └── useSellos.ts
│   │       ├── types/
│   │       │   └── index.ts
│   │       ├── api/
│   │       │   └── precios.api.ts
│   │       └── pages/
│   │           └── PreciosPage.tsx
│   │
│   ├── lib/
│   │   ├── api/
│   │   │   ├── client.ts                  # Axios instance
│   │   │   └── interceptors.ts            # Request/response interceptors
│   │   ├── utils/
│   │   │   ├── format.ts                  # formatCurrency, formatDate
│   │   │   ├── validation.ts              # Validaciones custom
│   │   │   └── cn.ts                      # Clase utility (shadcn)
│   │   └── constants/
│   │       └── index.ts                   # Constantes globales
│   │
│   ├── hooks/                              # Hooks globales
│   │   ├── useDebounce.ts
│   │   ├── useLocalStorage.ts
│   │   └── useToast.ts
│   │
│   ├── types/                              # Tipos globales compartidos
│   │   └── index.ts
│   │
│   ├── pages/                              # Páginas principales/layout
│   │   ├── HomePage.tsx
│   │   └── NotFoundPage.tsx
│   │
│   ├── App.tsx                             # Router principal
│   ├── main.tsx                            # Entry point
│   └── index.css                           # Estilos globales
│
├── .env.example                            # Ejemplo variables entorno
├── .env.local                              # Variables locales (git ignored)
├── .gitignore
├── components.json                         # Config shadcn
├── index.html
├── package.json
├── tailwind.config.js
├── tsconfig.json
├── vite.config.ts
└── README.md
```

---

## 🧩 Componentes: Clasificación y Responsabilidades

### **1. UI Components (`src/components/ui/`)**

Componentes de shadcn/ui - **NO modificar directamente**.

```tsx
// Generados por shadcn CLI
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
```

### **2. Shared Components (`src/components/shared/`)**

Componentes reutilizables across features.

**Ejemplo: `Layout.tsx`**
```tsx
import { Header } from './Header';
import { Sidebar } from './Sidebar';
import { Outlet } from 'react-router-dom';

export function Layout() {
  return (
    <div className="min-h-screen flex">
      <Sidebar />
      <div className="flex-1 flex flex-col">
        <Header />
        <main className="flex-1 p-6">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
```

### **3. Feature Components**

Componentes específicos de un feature.

**Ejemplo: `features/clientes/components/ClienteForm.tsx`**
```tsx
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Form, FormField, FormItem, FormLabel, FormControl, FormMessage } from '@/components/ui/form';

const clienteSchema = z.object({
  nombre: z.string().min(1, 'Nombre es requerido'),
  email: z.string().email('Email inválido'),
  telefono: z.string().optional(),
  empresa: z.string().optional(),
});

type ClienteFormData = z.infer<typeof clienteSchema>;

interface ClienteFormProps {
  initialData?: Partial<ClienteFormData>;
  onSubmit: (data: ClienteFormData) => void;
  isLoading?: boolean;
}

export function ClienteForm({ initialData, onSubmit, isLoading }: ClienteFormProps) {
  const form = useForm<ClienteFormData>({
    resolver: zodResolver(clienteSchema),
    defaultValues: initialData || {
      nombre: '',
      email: '',
      telefono: '',
      empresa: '',
    },
  });

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
        <FormField
          control={form.control}
          name="nombre"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Nombre *</FormLabel>
              <FormControl>
                <Input placeholder="Juan Pérez" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        {/* Otros campos... */}

        <Button type="submit" disabled={isLoading}>
          {isLoading ? 'Guardando...' : 'Guardar'}
        </Button>
      </form>
    </Form>
  );
}
```

---

## 🪝 Custom Hooks: Patrón y Ejemplos

### **Patrón de Custom Hooks**

Cada feature tiene sus hooks específicos para interactuar con la API.

**Estructura típica:**
```typescript
// features/clientes/hooks/useClientes.ts
import { useState, useEffect } from 'react';
import { ICliente } from '@/types';
import { clientesApi } from '../api/clientes.api';

export function useClientes(filters?: { q?: string; limit?: number; offset?: number }) {
  const [data, setData] = useState<ICliente[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    const fetchClientes = async () => {
      try {
        setLoading(true);
        const clientes = await clientesApi.getAll(filters);
        setData(clientes);
        setError(null);
      } catch (err) {
        setError(err as Error);
      } finally {
        setLoading(false);
      }
    };

    fetchClientes();
  }, [filters?.q, filters?.limit, filters?.offset]);

  return { data, loading, error, refetch: () => fetchClientes() };
}
```

**Mutation Hook:**
```typescript
// features/clientes/hooks/useCreateCliente.ts
import { useState } from 'react';
import { ICliente } from '@/types';
import { clientesApi } from '../api/clientes.api';

export function useCreateCliente() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<Error | null>(null);

  const createCliente = async (data: Omit<ICliente, 'id' | 'created_at' | 'updated_at'>) => {
    try {
      setLoading(true);
      setError(null);
      const newCliente = await clientesApi.create(data);
      return newCliente;
    } catch (err) {
      setError(err as Error);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  return { createCliente, loading, error };
}
```

---

## 📡 API Layer: Organización

Cada feature tiene su archivo de API que encapsula todas las llamadas al backend.

**Ejemplo: `features/clientes/api/clientes.api.ts`**
```typescript
import { apiClient } from '@/lib/api/client';
import { ICliente } from '@/types';

export const clientesApi = {
  getAll: async (filters?: { q?: string; limit?: number; offset?: number }) => {
    const params = new URLSearchParams();
    if (filters?.q) params.append('q', filters.q);
    if (filters?.limit) params.append('limit', filters.limit.toString());
    if (filters?.offset) params.append('offset', filters.offset.toString());

    const { data } = await apiClient.get<ICliente[]>(`/clientes?${params}`);
    return data;
  },

  getById: async (id: string) => {
    const { data } = await apiClient.get<ICliente>(`/clientes/${id}`);
    return data;
  },

  create: async (cliente: Omit<ICliente, 'id' | 'created_at' | 'updated_at'>) => {
    const { data } = await apiClient.post<ICliente>('/clientes', cliente);
    return data;
  },

  update: async (id: string, cliente: Partial<ICliente>) => {
    const { data } = await apiClient.put<ICliente>(`/clientes/${id}`, cliente);
    return data;
  },

  delete: async (id: string) => {
    await apiClient.delete(`/clientes/${id}`);
  },
};
```

---

## 🛣️ Routing: React Router v6

**`src/App.tsx`**
```tsx
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { Layout } from '@/components/shared/Layout';

// Pages
import HomePage from '@/pages/HomePage';
import NotFoundPage from '@/pages/NotFoundPage';

// Feature Pages (lazy loaded)
import { ClientesPage, ClienteDetailPage, ClienteFormPage } from '@/features/clientes/pages';
import { CotizacionesPage, NuevaCotizacionPage, CotizacionDetailPage } from '@/features/cotizaciones/pages';
import { PreciosPage } from '@/features/precios/pages';

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout />}>
          <Route index element={<HomePage />} />

          {/* Clientes */}
          <Route path="clientes" element={<ClientesPage />} />
          <Route path="clientes/nuevo" element={<ClienteFormPage />} />
          <Route path="clientes/:id" element={<ClienteDetailPage />} />
          <Route path="clientes/:id/editar" element={<ClienteFormPage />} />

          {/* Cotizaciones */}
          <Route path="cotizaciones" element={<CotizacionesPage />} />
          <Route path="cotizaciones/nueva" element={<NuevaCotizacionPage />} />
          <Route path="cotizaciones/:id" element={<CotizacionDetailPage />} />

          {/* Precios */}
          <Route path="precios" element={<PreciosPage />} />

          {/* 404 */}
          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Routes>
    </BrowserRouter>
  );
}

export default App;
```

---

## 🎨 Patrones de Diseño en Componentes

### **1. Composición sobre Herencia**

✅ **Bueno:**
```tsx
// Componente base
<Card>
  <CardHeader>
    <CardTitle>Título</CardTitle>
  </CardHeader>
  <CardContent>
    Contenido
  </CardContent>
</Card>

// Composición flexible
<Card>
  {/* Solo lo que necesitas */}
  <CardContent>Contenido simple</CardContent>
</Card>
```

❌ **Malo:**
```tsx
// Componente monolítico con todas las opciones
<SuperCard
  title="Título"
  content="Contenido"
  showHeader={true}
  showFooter={false}
  variant="outline"
  // ...20 props más
/>
```

### **2. Container/Presentational Pattern**

**Container (lógica):**
```tsx
// features/clientes/pages/ClientesPage.tsx
import { ClientesList } from '../components/ClientesList';
import { useClientes } from '../hooks/useClientes';

export function ClientesPage() {
  const { data, loading, error } = useClientes();

  if (loading) return <LoadingSpinner />;
  if (error) return <ErrorMessage message={error.message} />;

  return <ClientesList clientes={data} />;
}
```

**Presentational (UI):**
```tsx
// features/clientes/components/ClientesList.tsx
import { ICliente } from '@/types';

interface ClientesListProps {
  clientes: ICliente[];
}

export function ClientesList({ clientes }: ClientesListProps) {
  return (
    <div className="space-y-4">
      {clientes.map((cliente) => (
        <ClienteCard key={cliente.id} cliente={cliente} />
      ))}
    </div>
  );
}
```

### **3. Render Props / Children as Function**

```tsx
interface DataFetcherProps<T> {
  url: string;
  children: (data: T, loading: boolean, error: Error | null) => React.ReactNode;
}

function DataFetcher<T>({ url, children }: DataFetcherProps<T>) {
  const [data, setData] = useState<T | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    // fetch logic...
  }, [url]);

  return <>{children(data, loading, error)}</>;
}

// Uso
<DataFetcher<ICliente[]> url="/clientes">
  {(clientes, loading, error) => {
    if (loading) return <Spinner />;
    if (error) return <Error />;
    return <ClientesList clientes={clientes} />;
  }}
</DataFetcher>
```

---

## 🔄 Gestión de Estado

### **Cuándo usar cada tipo:**

| Tipo | Cuándo Usar | Herramienta |
|------|-------------|-------------|
| **Local** | UI state, form state temporal | `useState` |
| **Form** | State de formularios complejos | React Hook Form |
| **Server** | Datos de API (cache, refetch) | Custom hooks + useEffect |
| **Global** | Datos compartidos across app | Zustand (si necesario) |

**Evitar:**
- Levantar state innecesariamente
- Poner datos de API en estado global (usar custom hooks)
- Context API para datos frecuentes (performance)

---

## 📝 Convenciones de Nomenclatura

### **Archivos**
- Componentes: `PascalCase.tsx` (ClienteForm.tsx)
- Hooks: `camelCase.ts` (useClientes.ts)
- Utils: `camelCase.ts` (formatCurrency.ts)
- Types: `index.ts` (dentro de carpeta types/)
- API: `camelCase.api.ts` (clientes.api.ts)

### **Variables y Funciones**
- Variables: `camelCase`
- Constantes: `UPPER_SNAKE_CASE`
- Funciones: `camelCase`
- Componentes: `PascalCase`
- Tipos/Interfaces: `PascalCase` con prefijo `I` (ICliente)

### **Props Interfaces**
```typescript
// Siempre nombrar como: ComponentNameProps
interface ClienteFormProps {
  initialData?: ICliente;
  onSubmit: (data: ICliente) => void;
}
```

---

## ⚡ Performance Best Practices

### **1. Code Splitting**
```tsx
import { lazy, Suspense } from 'react';

const ClientesPage = lazy(() => import('./features/clientes/pages/ClientesPage'));

<Suspense fallback={<LoadingSpinner />}>
  <ClientesPage />
</Suspense>
```

### **2. Memoización**
```tsx
import { useMemo, useCallback } from 'react';

// useMemo para valores calculados costosos
const filteredClientes = useMemo(
  () => clientes.filter(c => c.nombre.includes(search)),
  [clientes, search]
);

// useCallback para funciones pasadas a hijos
const handleSubmit = useCallback(
  (data: ICliente) => {
    createCliente(data);
  },
  [createCliente]
);
```

### **3. React.memo**
```tsx
import { memo } from 'react';

export const ClienteCard = memo(({ cliente }: { cliente: ICliente }) => {
  return <Card>{/* ... */}</Card>;
});
```

---

## 🧪 Testing (Futuro)

Estructura de tests paralelela a código:

```
src/features/clientes/
├── components/
│   ├── ClienteForm.tsx
│   └── ClienteForm.test.tsx
├── hooks/
│   ├── useClientes.ts
│   └── useClientes.test.ts
└── ...
```

---

## 📚 Próximo Paso

Continúa con [03-features.md](03-features.md) para ver la implementación detallada de cada feature.
