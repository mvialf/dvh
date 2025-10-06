# 07 - IntegraciÛn con Backend

> **Ò Tiempo de lectura:** 12 minutos
> **=À Nivel:** Intermedio
> **<Ø Objetivo:** Entender la integraciÛn completa entre frontend y backend API

---

## =⁄ Tabla de Contenidos

1. [InformaciÛn del Backend](#1-informaciÛn-del-backend)
2. [Base URL y ConfiguraciÛn](#2-base-url-y-configuraciÛn)
3. [Endpoints Principales](#3-endpoints-principales)
4. [Formato de Respuestas](#4-formato-de-respuestas)
5. [Manejo de Errores](#5-manejo-de-errores)
6. [AutenticaciÛn (PrÛximamente)](#6-autenticaciÛn-prÛximamente)
7. [Ejemplos Completos](#7-ejemplos-completos)

---

## 1. InformaciÛn del Backend

### <◊ Arquitectura

El backend de DVHpro est· construido con:
- **Lenguaje:** Go 1.24+
- **Framework:** Chi Router v5
- **Base de datos:** Supabase PostgreSQL
- **Arquitectura:** Hexagonal (Ports & Adapters)

### =÷ DocumentaciÛn Completa del Backend

Para detalles tÈcnicos del backend, consulta:
- `../backend/README.md` - DocumentaciÛn principal
- `../backend/contexto/api.md` - Especificaciones completas de la API
- `../CLAUDE.md` (raÌz) - Overview del proyecto completo

---

## 2. Base URL y ConfiguraciÛn

### < URL Base

```typescript
const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1'
```

### ô ConfiguraciÛn (.env)

```bash
# Desarrollo
VITE_API_URL=http://localhost:8080/api/v1

# ProducciÛn (ejemplo)
VITE_API_URL=https://api.dvhpro.com/api/v1
```

### =' Axios Global Config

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

// Interceptors para auth (futuro)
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

export default api
```

---

## 3. Endpoints Principales

### =À MÛdulo: Precios (Solo GET)

```typescript
// GET /precios/vidrios
// Respuesta: { "data": [{ id, nombre, tipo, espesor_mm, precio_m2, activo }] }

// GET /precios/separadores
// Respuesta: { "data": [{ id, nombre, espesor_mm, precio_ml, activo }] }

// GET /precios/pulidos
// Respuesta: { "data": [{ id, nombre, tipo, precio_ml, activo }] }

// GET /precios/sellos
// Respuesta: { "data": [{ id, nombre, tipo, precio_ml, activo }] }
```

**Detalle:** Ver [api/precios.md](./api/precios.md)

### =e MÛdulo: Clientes (CRUD completo)

```typescript
// GET /clientes
// Query params: ?q=search&limit=50&offset=0
// Respuesta: { "data": [{ id, nombre, email?, telefono, direccion?, ... }] }

// GET /clientes/:id
// Respuesta: { "data": { id, nombre, ... } }

// POST /clientes
// Body: { nombre, email?, telefono, direccion? }
// Respuesta: { "data": { id, nombre, ... } }

// PUT /clientes/:id
// Body: { nombre?, email?, telefono?, direccion? }
// Respuesta: { "data": { id, nombre, ... } }
```

**Detalle:** Ver [api/clientes.md](./api/clientes.md)

### =  MÛdulo: Cotizaciones

```typescript
// GET /cotizaciones
// Query params: ?cliente_id=xxx&estado=xxx&limit=50&offset=0
// Respuesta: { "data": [{ id, numero, cliente, estado, total, ... }] }

// GET /cotizaciones/:id
// Respuesta: { "data": { id, numero, cliente, materiales, costos, ... } }

// POST /cotizaciones
// Body: { cliente_id, ancho_mm, alto_mm, vidrio_id, separador_id, ... }
// Respuesta: { "data": { id, numero, costos calculados, ... } }
```

**Detalle:** Ver [api/cotizaciones.md](./api/cotizaciones.md)

---

## 4. Formato de Respuestas

###  Respuesta Exitosa

Todas las respuestas exitosas siguen este formato:

```typescript
interface ApiSuccessResponse<T> {
  data: T
}

// Ejemplo: GET /clientes/123
{
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "nombre": "Juan PÈrez",
    "email": "juan@example.com",
    "telefono": "+54 9 11 1234-5678",
    "direccion": "Av. Siempre Viva 123",
    "creado_en": "2025-10-01T10:00:00Z",
    "actualizado_en": "2025-10-05T15:30:00Z"
  }
}

// Ejemplo: GET /clientes (lista)
{
  "data": [
    { "id": "...", "nombre": "Juan PÈrez", ... },
    { "id": "...", "nombre": "MarÌa GarcÌa", ... }
  ]
}
```

### L Respuesta de Error

```typescript
interface ApiErrorResponse {
  error: {
    code: string          // CÛdigo de error (ej: "CLIENTE_NOT_FOUND")
    message: string       // Mensaje legible para el usuario
    details?: Record<string, string[]>  // Detalles de validaciÛn (opcional)
  }
}

// Ejemplo: Cliente no encontrado (404)
{
  "error": {
    "code": "CLIENTE_NOT_FOUND",
    "message": "Cliente no encontrado"
  }
}

// Ejemplo: ValidaciÛn fallida (400)
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Errores de validaciÛn",
    "details": {
      "nombre": ["El nombre es requerido"],
      "telefono": ["El telÈfono debe tener al menos 10 dÌgitos"]
    }
  }
}

// Ejemplo: Error interno (500)
{
  "error": {
    "code": "INTERNAL_SERVER_ERROR",
    "message": "Error interno del servidor"
  }
}
```

### =À CÛdigos de Error Comunes

| CÛdigo HTTP | CÛdigo de Error | DescripciÛn |
|-------------|----------------|-------------|
| `400` | `VALIDATION_ERROR` | Datos de entrada inv·lidos |
| `400` | `INVALID_UUID` | UUID malformado |
| `404` | `CLIENTE_NOT_FOUND` | Cliente no encontrado |
| `404` | `COTIZACION_NOT_FOUND` | CotizaciÛn no encontrada |
| `404` | `PRECIO_NOT_FOUND` | Precio no encontrado |
| `500` | `INTERNAL_SERVER_ERROR` | Error interno del servidor |
| `500` | `DATABASE_ERROR` | Error de base de datos |

---

## 5. Manejo de Errores

### =· Estrategia de Manejo de Errores

```typescript
import axios, { AxiosError } from 'axios'
import { toast } from 'sonner'

interface ApiError {
  code: string
  message: string
  details?: Record<string, string[]>
}

//  Helper para extraer error de la respuesta
export function getApiError(error: unknown): ApiError {
  if (axios.isAxiosError(error)) {
    const apiError = error.response?.data?.error
    if (apiError) {
      return apiError
    }

    // Errores de red (sin respuesta del servidor)
    if (error.request && !error.response) {
      return {
        code: 'NETWORK_ERROR',
        message: 'Error de conexiÛn. Verifica tu conexiÛn a internet.'
      }
    }

    // Timeout
    if (error.code === 'ECONNABORTED') {
      return {
        code: 'TIMEOUT_ERROR',
        message: 'La solicitud tardÛ demasiado tiempo. Intenta de nuevo.'
      }
    }
  }

  // Error desconocido
  return {
    code: 'UNKNOWN_ERROR',
    message: 'OcurriÛ un error inesperado'
  }
}

//  Helper para mostrar error al usuario
export function handleApiError(error: unknown): void {
  const apiError = getApiError(error)

  // Mostrar detalles de validaciÛn si existen
  if (apiError.details) {
    const errors = Object.values(apiError.details).flat()
    toast.error(errors.join(', '))
  } else {
    toast.error(apiError.message)
  }

  // Logging para debugging
  console.error('[API Error]', {
    code: apiError.code,
    message: apiError.message,
    details: apiError.details
  })
}
```

### =° Uso en Componentes

```typescript
//  Ejemplo completo de manejo de errores
async function handleCreateCliente(data: CreateClienteDTO) {
  try {
    const cliente = await clientesAPI.create(data)
    toast.success('Cliente creado exitosamente')
    navigate(`/clientes/${cliente.id}`)
  } catch (error) {
    handleApiError(error)
    // O manejo especÌfico:
    const apiError = getApiError(error)
    if (apiError.code === 'VALIDATION_ERROR') {
      // Mostrar errores en el formulario
      if (apiError.details) {
        Object.entries(apiError.details).forEach(([field, errors]) => {
          setError(field as keyof CreateClienteDTO, {
            type: 'server',
            message: errors.join(', ')
          })
        })
      }
    }
  }
}
```

### = Retry Logic (Opcional)

```typescript
import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL,
  timeout: 10000
})

// Interceptor para retry en errores 5xx
api.interceptors.response.use(
  (response) => response,
  async (error) => {
    const config = error.config

    // Retry solo en errores 5xx y si no se ha reintentado antes
    if (
      error.response?.status >= 500 &&
      !config._retry
    ) {
      config._retry = true

      // Esperar 1 segundo antes de reintentar
      await new Promise((resolve) => setTimeout(resolve, 1000))

      return api(config)
    }

    return Promise.reject(error)
  }
)
```

---

## 6. AutenticaciÛn (PrÛximamente)

> **† NOTA:** La autenticaciÛn a˙n no est· implementada. Esta secciÛn describe el diseÒo futuro.

### = Flujo de AutenticaciÛn (Supabase Auth)

```typescript
// 1. Login
const { data, error } = await supabase.auth.signInWithPassword({
  email: 'user@example.com',
  password: 'password'
})

if (data.session) {
  localStorage.setItem('auth_token', data.session.access_token)
}

// 2. Agregar token a requests
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('auth_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 3. Logout
await supabase.auth.signOut()
localStorage.removeItem('auth_token')
```

### =· ProtecciÛn de Rutas

```typescript
// Componente ProtectedRoute (futuro)
function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { user, loading } = useAuth()

  if (loading) return <div>Loading...</div>

  if (!user) {
    return <Navigate to="/login" />
  }

  return <>{children}</>
}

// Uso
<Route
  path="/clientes"
  element={
    <ProtectedRoute>
      <ClientesPage />
    </ProtectedRoute>
  }
/>
```

---

## 7. Ejemplos Completos

### =› Ejemplo 1: Crear CotizaciÛn

```typescript
// 1. Definir tipos
interface CreateCotizacionDTO {
  cliente_id: string
  ancho_mm: number
  alto_mm: number
  vidrio_id: string
  separador_id: string
  pulido_id: string
  sello_id: string
  cantidad: number
  notas?: string
}

interface Cotizacion {
  id: string
  numero: string
  cliente: {
    id: string
    nombre: string
  }
  dimensiones: {
    ancho_mm: number
    alto_mm: number
    area_m2: number
    perimetro_ml: number
  }
  materiales: {
    vidrio: { nombre: string }
    separador: { nombre: string }
    pulido: { nombre: string }
    sello: { nombre: string }
  }
  costos: {
    vidrio: number
    separador: number
    pulido: number
    sello: number
    subtotal: number
    total: number
  }
  cantidad: number
  estado: string
  creado_en: string
}

// 2. API Module
export const cotizacionesAPI = {
  create: async (data: CreateCotizacionDTO): Promise<Cotizacion> => {
    const response = await api.post('/cotizaciones', data)
    return response.data.data
  }
}

// 3. Uso en componente
function NuevaCotizacionPage() {
  const navigate = useNavigate()

  const handleSubmit = async (data: CreateCotizacionDTO) => {
    try {
      const cotizacion = await cotizacionesAPI.create(data)
      toast.success(`CotizaciÛn ${cotizacion.numero} creada`)
      navigate(`/cotizaciones/${cotizacion.id}`)
    } catch (error) {
      handleApiError(error)
    }
  }

  return <CotizacionForm onSubmit={handleSubmit} />
}
```

### = Ejemplo 2: Listar con PaginaciÛn y B˙squeda

```typescript
// 1. Tipos
interface ClienteListParams {
  q?: string        // B˙squeda
  limit?: number    // Items por p·gina
  offset?: number   // Offset para paginaciÛn
}

// 2. API Module
export const clientesAPI = {
  getAll: async (params?: ClienteListParams): Promise<Cliente[]> => {
    const response = await api.get('/clientes', { params })
    return response.data.data
  }
}

// 3. Store con paginaciÛn
interface ClienteState {
  clientes: Cliente[]
  loading: boolean
  error: string | null
  totalCount: number
  currentPage: number
  pageSize: number

  fetchClientes: (page: number, search?: string) => Promise<void>
}

export const useClienteStore = create<ClienteState>((set, get) => ({
  clientes: [],
  loading: false,
  error: null,
  totalCount: 0,
  currentPage: 1,
  pageSize: 50,

  fetchClientes: async (page = 1, search = '') => {
    set({ loading: true, error: null })
    try {
      const offset = (page - 1) * get().pageSize
      const clientes = await clientesAPI.getAll({
        q: search,
        limit: get().pageSize,
        offset
      })
      set({
        clientes,
        currentPage: page,
        loading: false
      })
    } catch (error) {
      set({ error: getApiError(error).message, loading: false })
    }
  }
}))

// 4. Componente con b˙squeda y paginaciÛn
function ClientesPage() {
  const [search, setSearch] = useState('')
  const { clientes, loading, currentPage, fetchClientes } = useClienteStore()

  useEffect(() => {
    fetchClientes(1, search)
  }, [search])

  return (
    <div>
      <Input
        value={search}
        onChange={(e) => setSearch(e.target.value)}
        placeholder="Buscar clientes..."
      />

      {loading ? (
        <div>Cargando...</div>
      ) : (
        <>
          <ClienteList clientes={clientes} />
          <Pagination
            currentPage={currentPage}
            onPageChange={(page) => fetchClientes(page, search)}
          />
        </>
      )}
    </div>
  )
}
```

---

## = Enlaces Relacionados

### DocumentaciÛn del Backend

- **API Completa:** `../../backend/contexto/api.md`
- **Arquitectura:** `../../backend/README.md`
- **C·lculos DVH:** `../../backend/contexto/calculator.md`

### Especificaciones de API (Frontend)

- [API de Clientes](./api/clientes.md)
- [API de Cotizaciones](./api/cotizaciones.md)
- [API de Precios](./api/precios.md)

---

## =À Checklist de IntegraciÛn

Antes de hacer requests al backend, verifica:

- [ ]  Backend corriendo en `http://localhost:8080`
- [ ]  Variable `VITE_API_URL` configurada en `.env`
- [ ]  Tipos TypeScript definidos seg˙n la respuesta del backend
- [ ]  Manejo de errores implementado
- [ ]  Toast notifications para feedback al usuario
- [ ]  Loading states durante requests
- [ ]  ValidaciÛn de datos antes de enviar al backend

---

**=÷ DocumentaciÛn relacionada:**
- [ê 06 - Roadmap](./06-roadmap.md)
- [í API: Clientes](./api/clientes.md)
- [í API: Cotizaciones](./api/cotizaciones.md)
- [ë Õndice General](./README.md)
