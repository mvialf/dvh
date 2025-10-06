# 04 - Patrones de CÛdigo Frontend

> **Ò Tiempo de lectura:** 15 minutos
> **=À Nivel:** Intermedio
> **<Ø Objetivo:** Dominar los patrones de cÛdigo del stack tecnolÛgico del frontend

---

## =⁄ Tabla de Contenidos

1. [Componentes shadcn/ui](#1-componentes-shadcnui)
2. [Estilos con Tailwind CSS](#2-estilos-con-tailwind-css)
3. [Manejo de Estado con Zustand](#3-manejo-de-estado-con-zustand)
4. [API Calls con Axios](#4-api-calls-con-axios)
5. [Formularios con react-hook-form + Zod](#5-formularios-con-react-hook-form--zod)
6. [Routing con React Router v7](#6-routing-con-react-router-v7)
7. [Dark Mode con next-themes](#7-dark-mode-con-next-themes)
8. [Notificaciones con Sonner](#8-notificaciones-con-sonner)

---

## 1. Componentes shadcn/ui

### <Ø FilosofÌa

**IMPORTANTE:** Los componentes en `src/components/ui/` son generados por shadcn/ui CLI.

```bash
# Para agregar un nuevo componente shadcn/ui
npx shadcn@latest add <component-name>

# Ejemplos:
npx shadcn@latest add button
npx shadcn@latest add dialog
npx shadcn@latest add select
```

### † Reglas de Oro

- **NO edites manualmente** estos archivos a menos que sepas lo que haces
- Si necesitas customizar, **crea un wrapper** en `components/shared/`
- Los componentes shadcn/ui son tuyo, no es una dependencia externa
- Est·n en tu cÛdigo fuente y puedes modificarlos si es necesario

### =Ê Componentes Disponibles

- **Forms:** button, input, label, textarea, select
- **Overlays:** dialog, sheet, dropdown-menu, tooltip
- **Navigation:** tabs, separator
- **Feedback:** progress, skeleton
- **Layout:** sidebar
- **Notifications:** sonner (toast notifications)

### =° Ejemplo de Uso

```tsx
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'

function MiComponente() {
  return (
    <Dialog>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>TÌtulo del Dialog</DialogTitle>
        </DialogHeader>
        <p>Contenido del dialog</p>
        <Button variant="outline">Cerrar</Button>
      </DialogContent>
    </Dialog>
  )
}
```

---

## 2. Estilos con Tailwind CSS

### <® Principio: Utility-First

Usa Tailwind utility classes directamente en JSX:

```tsx
//  Bueno
<div className="flex items-center gap-4 p-6 bg-background rounded-lg shadow-sm">
  <Button variant="outline" size="lg">Click me</Button>
</div>

// L Evitar CSS modules o styled-components
```

### =' Helper `cn()` para Condicionales

El helper `cn()` de `@/lib/utils` permite combinar clases de forma limpia:

```tsx
import { cn } from "@/lib/utils"

<div className={cn(
  "base-classes p-4 rounded",
  isActive && "bg-blue-500 text-white",
  error && "border-red-500 border-2",
  size === "lg" && "text-lg p-6"
)}>
  Contenido din·mico
</div>
```

### < Soporte de Dark Mode

Tailwind autom·ticamente maneja el prefijo `dark:`:

```tsx
<div className="bg-white dark:bg-gray-900 text-black dark:text-white">
  Este texto se adapta al tema
</div>

<Button className="bg-blue-500 hover:bg-blue-600 dark:bg-blue-700 dark:hover:bg-blue-800">
  BotÛn con hover states para ambos temas
</Button>
```

### =– Responsive Design

```tsx
<div className="
  grid grid-cols-1           // Mobile: 1 columna
  md:grid-cols-2             // Tablet: 2 columnas
  lg:grid-cols-3             // Desktop: 3 columnas
  gap-4 p-4
">
  {items.map(item => <Card key={item.id} {...item} />)}
</div>
```

---

## 3. Manejo de Estado con Zustand

### <◊ Estructura de Store

Cada feature tiene su propio store en `features/<feature>/stores/`:

```typescript
// Ejemplo: clienteStore.ts
import { create } from 'zustand'
import type { Cliente } from '../types/cliente.types'
import { clientesAPI } from '../api/clientes.api'

interface ClienteState {
  // Estado
  clientes: Cliente[]
  loading: boolean
  error: string | null

  // Actions
  fetchClientes: () => Promise<void>
  createCliente: (data: CreateClienteDTO) => Promise<Cliente>
  updateCliente: (id: string, data: UpdateClienteDTO) => Promise<void>
  deleteCliente: (id: string) => Promise<void>
}

export const useClienteStore = create<ClienteState>((set, get) => ({
  // Estado inicial
  clientes: [],
  loading: false,
  error: null,

  // Actions
  fetchClientes: async () => {
    set({ loading: true, error: null })
    try {
      const clientes = await clientesAPI.getAll()
      set({ clientes, loading: false })
    } catch (error) {
      set({ error: error.message, loading: false })
    }
  },

  createCliente: async (data) => {
    const cliente = await clientesAPI.create(data)
    set({ clientes: [...get().clientes, cliente] })
    return cliente
  },

  updateCliente: async (id, data) => {
    await clientesAPI.update(id, data)
    set({
      clientes: get().clientes.map(c =>
        c.id === id ? { ...c, ...data } : c
      )
    })
  },

  deleteCliente: async (id) => {
    await clientesAPI.delete(id)
    set({
      clientes: get().clientes.filter(c => c.id !== id)
    })
  }
}))
```

### <Ø Uso en Componentes

```tsx
import { useClienteStore } from '@/features/clientes/stores/clienteStore'

function ClienteList() {
  // Selector especÌfico (solo re-renderiza si cambian estos valores)
  const { clientes, loading, fetchClientes } = useClienteStore()

  useEffect(() => {
    fetchClientes()
  }, [fetchClientes])

  if (loading) return <div>Cargando...</div>

  return (
    <div className="grid gap-4">
      {clientes.map(cliente => (
        <ClienteCard key={cliente.id} cliente={cliente} />
      ))}
    </div>
  )
}
```

### =° Selectores Optimizados

```tsx
// L Malo: Re-renderiza en cada cambio del store
const store = useClienteStore()

//  Bueno: Solo re-renderiza si cambian los valores especÌficos
const clientes = useClienteStore(state => state.clientes)
const loading = useClienteStore(state => state.loading)

//  Mejor: Selector m˙ltiple optimizado
const { clientes, loading } = useClienteStore(
  state => ({ clientes: state.clientes, loading: state.loading })
)
```

---

## 4. API Calls con Axios

### < Estructura de API Module

Cada feature tiene su mÛdulo API en `features/<feature>/api/`:

```typescript
// Ejemplo: clientes.api.ts
import axios from 'axios'
import type { Cliente, CreateClienteDTO, UpdateClienteDTO } from '../types/cliente.types'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1'

export const clientesAPI = {
  getAll: async (params?: { q?: string; limit?: number; offset?: number }): Promise<Cliente[]> => {
    const { data } = await axios.get(`${API_URL}/clientes`, { params })
    return data.data
  },

  getById: async (id: string): Promise<Cliente> => {
    const { data } = await axios.get(`${API_URL}/clientes/${id}`)
    return data.data
  },

  create: async (cliente: CreateClienteDTO): Promise<Cliente> => {
    const { data } = await axios.post(`${API_URL}/clientes`, cliente)
    return data.data
  },

  update: async (id: string, cliente: UpdateClienteDTO): Promise<Cliente> => {
    const { data } = await axios.put(`${API_URL}/clientes/${id}`, cliente)
    return data.data
  },

  delete: async (id: string): Promise<void> => {
    await axios.delete(`${API_URL}/clientes/${id}`)
  }
}
```

### =· Manejo de Errores

```typescript
import { toast } from 'sonner'

try {
  await clientesAPI.create(data)
  toast.success('Cliente creado exitosamente')
} catch (error) {
  if (axios.isAxiosError(error)) {
    const message = error.response?.data?.error?.message || 'Error al crear cliente'
    toast.error(message)

    // Logging para debugging
    console.error('API Error:', {
      status: error.response?.status,
      data: error.response?.data,
      message
    })
  } else {
    toast.error('Error inesperado')
  }
}
```

### = Interceptors (ConfiguraciÛn Global)

```typescript
// src/lib/axios.ts
import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// Request interceptor (agregar auth token)
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('auth_token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error)
)

// Response interceptor (manejo global de errores)
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // Redirect a login
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export default api
```

---

## 5. Formularios con react-hook-form + Zod

### <Ø PatrÛn Est·ndar para Formularios

```tsx
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { toast } from 'sonner'

// 1. Definir schema de validaciÛn con Zod
const clienteSchema = z.object({
  nombre: z.string().min(1, 'Nombre es requerido'),
  email: z.string().email('Email inv·lido').optional().or(z.literal('')),
  telefono: z.string().min(1, 'TelÈfono es requerido'),
  direccion: z.string().optional()
})

// 2. Inferir tipo TypeScript desde el schema
type ClienteFormData = z.infer<typeof clienteSchema>

// 3. Usar en componente
function ClienteForm() {
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
    reset
  } = useForm<ClienteFormData>({
    resolver: zodResolver(clienteSchema),
    defaultValues: {
      nombre: '',
      email: '',
      telefono: '',
      direccion: ''
    }
  })

  const onSubmit = async (data: ClienteFormData) => {
    try {
      await clientesAPI.create(data)
      toast.success('Cliente creado exitosamente')
      reset() // Limpiar formulario
    } catch (error) {
      toast.error('Error al crear cliente')
    }
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
      <div>
        <Label htmlFor="nombre">Nombre *</Label>
        <Input
          id="nombre"
          {...register('nombre')}
          placeholder="Juan PÈrez"
        />
        {errors.nombre && (
          <span className="text-sm text-red-500">{errors.nombre.message}</span>
        )}
      </div>

      <div>
        <Label htmlFor="email">Email</Label>
        <Input
          id="email"
          type="email"
          {...register('email')}
          placeholder="juan@example.com"
        />
        {errors.email && (
          <span className="text-sm text-red-500">{errors.email.message}</span>
        )}
      </div>

      <div>
        <Label htmlFor="telefono">TelÈfono *</Label>
        <Input
          id="telefono"
          {...register('telefono')}
          placeholder="+54 9 11 1234-5678"
        />
        {errors.telefono && (
          <span className="text-sm text-red-500">{errors.telefono.message}</span>
        )}
      </div>

      <Button type="submit" disabled={isSubmitting}>
        {isSubmitting ? 'Guardando...' : 'Guardar Cliente'}
      </Button>
    </form>
  )
}
```

### =‡ Validaciones Customizadas con Zod

```typescript
const cotizacionSchema = z.object({
  cliente_id: z.string().uuid('ID de cliente inv·lido'),

  ancho_mm: z.number()
    .min(300, 'Ancho mÌnimo: 300mm')
    .max(3000, 'Ancho m·ximo: 3000mm'),

  alto_mm: z.number()
    .min(300, 'Alto mÌnimo: 300mm')
    .max(3000, 'Alto m·ximo: 3000mm'),

  vidrio_id: z.string().uuid(),
  separador_id: z.string().uuid(),
  pulido_id: z.string().uuid(),
  sello_id: z.string().uuid(),

  cantidad: z.number()
    .int('Cantidad debe ser un n˙mero entero')
    .min(1, 'Cantidad mÌnima: 1')
    .max(999, 'Cantidad m·xima: 999'),

  notas: z.string().max(500, 'M·ximo 500 caracteres').optional()
}).refine(
  (data) => data.ancho_mm * data.alto_mm <= 6_000_000, // 6m≤
  { message: '¡rea m·xima: 6m≤', path: ['alto_mm'] }
)
```

---

## 6. Routing con React Router v7

### =˙ DefiniciÛn de Rutas (App.tsx)

```tsx
import { BrowserRouter, Routes, Route } from 'react-router-dom'

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Layout />}>
          <Route index element={<HomePage />} />

          {/* Rutas de Clientes */}
          <Route path="clientes">
            <Route index element={<ClientesPage />} />
            <Route path="nuevo" element={<ClienteFormPage />} />
            <Route path=":id" element={<ClienteDetailPage />} />
            <Route path=":id/editar" element={<ClienteFormPage />} />
          </Route>

          {/* Rutas de Cotizaciones */}
          <Route path="cotizaciones">
            <Route index element={<CotizacionesPage />} />
            <Route path="nueva" element={<NuevaCotizacionPage />} />
            <Route path=":id" element={<CotizacionDetailPage />} />
          </Route>
        </Route>

        {/* 404 */}
        <Route path="*" element={<NotFoundPage />} />
      </Routes>
    </BrowserRouter>
  )
}
```

### >Ì NavegaciÛn Program·tica

```tsx
import { useNavigate } from 'react-router-dom'

function MiComponente() {
  const navigate = useNavigate()

  const handleSuccess = () => {
    navigate('/clientes')
  }

  const handleBack = () => {
    navigate(-1) // Volver atr·s
  }

  const handleClienteDetail = (id: string) => {
    navigate(`/clientes/${id}`)
  }

  return (
    <>
      <Button onClick={handleSuccess}>Ir a Clientes</Button>
      <Button onClick={handleBack}>Volver</Button>
    </>
  )
}
```

### = Links Declarativos

```tsx
import { Link, NavLink } from 'react-router-dom'

// Link simple
<Link to="/clientes" className="text-blue-500 hover:underline">
  Ver Clientes
</Link>

// NavLink con clase activa
<NavLink
  to="/clientes"
  className={({ isActive }) =>
    isActive ? 'text-blue-600 font-bold' : 'text-gray-600'
  }
>
  Clientes
</NavLink>
```

### =À Acceder a Par·metros de Ruta

```tsx
import { useParams } from 'react-router-dom'

function ClienteDetailPage() {
  const { id } = useParams<{ id: string }>()

  useEffect(() => {
    if (id) {
      fetchCliente(id)
    }
  }, [id])

  return <div>Cliente ID: {id}</div>
}
```

### = Query Params

```tsx
import { useSearchParams } from 'react-router-dom'

function ClientesPage() {
  const [searchParams, setSearchParams] = useSearchParams()

  const search = searchParams.get('q') || ''
  const page = parseInt(searchParams.get('page') || '1')

  const handleSearch = (query: string) => {
    setSearchParams({ q: query, page: '1' })
  }

  return (
    <div>
      <input
        value={search}
        onChange={(e) => handleSearch(e.target.value)}
      />
    </div>
  )
}
```

---

## 7. Dark Mode con next-themes

### < ConfiguraciÛn Global (main.tsx)

```tsx
import { ThemeProvider } from 'next-themes'

<ThemeProvider
  attribute="class"
  defaultTheme="system"
  enableSystem
  storageKey="dvhpro-theme"
>
  <App />
</ThemeProvider>
```

### = Toggle de Tema (ModeToggle.tsx)

```tsx
import { useTheme } from 'next-themes'
import { Moon, Sun } from 'lucide-react'
import { Button } from '@/components/ui/button'

function ModeToggle() {
  const { theme, setTheme } = useTheme()

  return (
    <Button
      variant="ghost"
      size="icon"
      onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}
    >
      <Sun className="h-5 w-5 rotate-0 scale-100 transition-all dark:-rotate-90 dark:scale-0" />
      <Moon className="absolute h-5 w-5 rotate-90 scale-0 transition-all dark:rotate-0 dark:scale-100" />
      <span className="sr-only">Toggle theme</span>
    </Button>
  )
}
```

### <® Dropdown de Temas

```tsx
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

function ThemeSelector() {
  const { setTheme } = useTheme()

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="outline">Tema</Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent>
        <DropdownMenuItem onClick={() => setTheme('light')}>
            Claro
        </DropdownMenuItem>
        <DropdownMenuItem onClick={() => setTheme('dark')}>
          < Oscuro
        </DropdownMenuItem>
        <DropdownMenuItem onClick={() => setTheme('system')}>
          =ª Sistema
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
```

---

## 8. Notificaciones con Sonner

### = Tipos de Toast

```tsx
import { toast } from 'sonner'

// Success
toast.success('OperaciÛn exitosa')

// Error
toast.error('Algo saliÛ mal')

// Info
toast.info('InformaciÛn importante')

// Warning
toast.warning('Cuidado con esto')

// Custom (con JSX)
toast.custom((t) => (
  <div className="bg-white p-4 rounded shadow">
    Custom notification content
  </div>
))
```

### Û Toast con Promise

```tsx
toast.promise(
  fetchData(),
  {
    loading: 'Cargando datos...',
    success: 'Datos cargados exitosamente',
    error: 'Error al cargar datos'
  }
)
```

### <® Toast con Acciones

```tsx
toast('Evento creado', {
  description: 'El evento se guardÛ correctamente',
  action: {
    label: 'Deshacer',
    onClick: () => console.log('Deshacer')
  }
})
```

### ô ConfiguraciÛn Avanzada

```tsx
toast.success('Cliente actualizado', {
  duration: 5000, // 5 segundos
  position: 'top-right',
  dismissible: true,
  onDismiss: () => console.log('Toast cerrado'),
  onAutoClose: () => console.log('Toast auto-cerrado')
})
```

---

## <ì Resumen de Mejores Pr·cticas

| TecnologÌa |  Hacer | L Evitar |
|------------|---------|----------|
| **shadcn/ui** | Usar componentes tal cual, crear wrappers si necesitas customizar | Editar directamente los archivos en `ui/` |
| **Tailwind** | Usar utility classes, helper `cn()` para condicionales | CSS modules, styled-components |
| **Zustand** | Un store por feature, selectores especÌficos | Store global gigante, usar todo el state |
| **Axios** | MÛdulo API por feature, manejo de errores consistente | Fetch API directamente, errores sin manejar |
| **RHF + Zod** | Schema de validaciÛn primero, inferir tipos | Validaciones manuales, tipos duplicados |
| **React Router** | Rutas anidadas, navegaciÛn program·tica | Links con `<a href>`, window.location |
| **next-themes** | `useTheme()` hook, clases `dark:` en Tailwind | CSS variables manuales |
| **Sonner** | Toast para feedback inmediato | Alerts nativos, console.log |

---

## =⁄ Referencias

- [shadcn/ui Components](https://ui.shadcn.com)
- [Tailwind CSS Docs](https://tailwindcss.com/docs)
- [Zustand Documentation](https://zustand-demo.pmnd.rs)
- [Axios Documentation](https://axios-http.com/docs/intro)
- [React Hook Form](https://react-hook-form.com)
- [Zod Documentation](https://zod.dev)
- [React Router v7](https://reactrouter.com)
- [next-themes](https://github.com/pacocoursey/next-themes)
- [Sonner](https://sonner.emilkowal.ski)

---

**=÷ DocumentaciÛn relacionada:**
- [ê 03 - Features y Componentes](./03-features-y-componentes.md)
- [í 05 - Convenciones de CÛdigo](./05-convenciones.md)
- [ë Õndice General](./README.md)
