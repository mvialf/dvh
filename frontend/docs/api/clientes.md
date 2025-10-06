# API de Clientes

> **=Õ Base URL:** `/api/v1/clientes`
> **= Auth:** No (prÛximamente con Supabase Auth)

---

## =⁄ Tabla de Contenidos

1. [Endpoints](#endpoints)
2. [Tipos TypeScript](#tipos-typescript)
3. [MÛdulo API (clientes.api.ts)](#mÛdulo-api)
4. [Ejemplos de Uso](#ejemplos-de-uso)
5. [Manejo de Errores](#manejo-de-errores)

---

## Endpoints

### `GET /clientes`

Obtiene una lista de clientes con soporte para b˙squeda y paginaciÛn.

**Query Parameters:**

| Par·metro | Tipo | Requerido | Default | DescripciÛn |
|-----------|------|-----------|---------|-------------|
| `q` | string | No | - | B˙squeda por nombre, email o telÈfono |
| `limit` | number | No | 50 | Cantidad de resultados (max: 100) |
| `offset` | number | No | 0 | Offset para paginaciÛn |

**Respuesta exitosa (200):**

```json
{
  "data": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "nombre": "Juan PÈrez",
      "email": "juan@example.com",
      "telefono": "+54 9 11 1234-5678",
      "direccion": "Av. Siempre Viva 123, CABA",
      "creado_en": "2025-10-01T10:00:00Z",
      "actualizado_en": "2025-10-05T15:30:00Z"
    }
  ]
}
```

**Errores posibles:**

| CÛdigo | DescripciÛn |
|--------|-------------|
| `400` | Query params inv·lidos |
| `500` | Error interno del servidor |

---

### `GET /clientes/:id`

Obtiene un cliente especÌfico por su ID.

**Path Parameters:**

| Par·metro | Tipo | DescripciÛn |
|-----------|------|-------------|
| `id` | UUID | ID del cliente |

**Respuesta exitosa (200):**

```json
{
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "nombre": "Juan PÈrez",
    "email": "juan@example.com",
    "telefono": "+54 9 11 1234-5678",
    "direccion": "Av. Siempre Viva 123, CABA",
    "creado_en": "2025-10-01T10:00:00Z",
    "actualizado_en": "2025-10-05T15:30:00Z"
  }
}
```

**Errores posibles:**

| CÛdigo | Error Code | DescripciÛn |
|--------|------------|-------------|
| `400` | `INVALID_UUID` | UUID malformado |
| `404` | `CLIENTE_NOT_FOUND` | Cliente no encontrado |
| `500` | `INTERNAL_SERVER_ERROR` | Error interno |

---

### `POST /clientes`

Crea un nuevo cliente.

**Request Body:**

```json
{
  "nombre": "Juan PÈrez",
  "email": "juan@example.com",
  "telefono": "+54 9 11 1234-5678",
  "direccion": "Av. Siempre Viva 123, CABA"
}
```

**Validaciones:**

| Campo | Regla | Mensaje |
|-------|-------|---------|
| `nombre` | Requerido, min 1 char | "El nombre es requerido" |
| `email` | Email v·lido o vacÌo | "Email inv·lido" |
| `telefono` | Requerido, min 1 char | "El telÈfono es requerido" |
| `direccion` | Opcional | - |

**Respuesta exitosa (201):**

```json
{
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "nombre": "Juan PÈrez",
    "email": "juan@example.com",
    "telefono": "+54 9 11 1234-5678",
    "direccion": "Av. Siempre Viva 123, CABA",
    "creado_en": "2025-10-06T10:00:00Z",
    "actualizado_en": "2025-10-06T10:00:00Z"
  }
}
```

**Errores posibles:**

| CÛdigo | Error Code | DescripciÛn |
|--------|------------|-------------|
| `400` | `VALIDATION_ERROR` | Datos de entrada inv·lidos |
| `500` | `DATABASE_ERROR` | Error al guardar en base de datos |

---

### `PUT /clientes/:id`

Actualiza un cliente existente.

**Path Parameters:**

| Par·metro | Tipo | DescripciÛn |
|-----------|------|-------------|
| `id` | UUID | ID del cliente a actualizar |

**Request Body:** (todos los campos son opcionales)

```json
{
  "nombre": "Juan Carlos PÈrez",
  "email": "juancarlos@example.com",
  "telefono": "+54 9 11 8765-4321",
  "direccion": "Calle Nueva 456, CABA"
}
```

**Respuesta exitosa (200):**

```json
{
  "data": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "nombre": "Juan Carlos PÈrez",
    "email": "juancarlos@example.com",
    "telefono": "+54 9 11 8765-4321",
    "direccion": "Calle Nueva 456, CABA",
    "creado_en": "2025-10-01T10:00:00Z",
    "actualizado_en": "2025-10-06T11:00:00Z"
  }
}
```

**Errores posibles:**

| CÛdigo | Error Code | DescripciÛn |
|--------|------------|-------------|
| `400` | `INVALID_UUID` | UUID malformado |
| `400` | `VALIDATION_ERROR` | Datos inv·lidos |
| `404` | `CLIENTE_NOT_FOUND` | Cliente no encontrado |
| `500` | `DATABASE_ERROR` | Error al actualizar |

---

## Tipos TypeScript

```typescript
// features/clientes/types/cliente.types.ts

/**
 * Cliente entity (modelo completo)
 */
export interface Cliente {
  id: string
  nombre: string
  email?: string | null
  telefono: string
  direccion?: string | null
  creado_en: string  // ISO 8601 timestamp
  actualizado_en: string
}

/**
 * DTO para crear un nuevo cliente
 */
export interface CreateClienteDTO {
  nombre: string
  email?: string
  telefono: string
  direccion?: string
}

/**
 * DTO para actualizar un cliente (todos los campos opcionales)
 */
export interface UpdateClienteDTO {
  nombre?: string
  email?: string
  telefono?: string
  direccion?: string
}

/**
 * Params para el listado de clientes
 */
export interface ClienteListParams {
  q?: string        // B˙squeda por nombre/email/telÈfono
  limit?: number    // Cantidad de resultados (default: 50)
  offset?: number   // Offset para paginaciÛn
}
```

---

## MÛdulo API

```typescript
// features/clientes/api/clientes.api.ts

import axios from 'axios'
import type {
  Cliente,
  CreateClienteDTO,
  UpdateClienteDTO,
  ClienteListParams
} from '../types/cliente.types'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1'

export const clientesAPI = {
  /**
   * Obtener lista de clientes
   */
  getAll: async (params?: ClienteListParams): Promise<Cliente[]> => {
    const { data } = await axios.get<{ data: Cliente[] }>(
      `${API_URL}/clientes`,
      { params }
    )
    return data.data
  },

  /**
   * Obtener cliente por ID
   */
  getById: async (id: string): Promise<Cliente> => {
    const { data } = await axios.get<{ data: Cliente }>(
      `${API_URL}/clientes/${id}`
    )
    return data.data
  },

  /**
   * Crear nuevo cliente
   */
  create: async (cliente: CreateClienteDTO): Promise<Cliente> => {
    const { data } = await axios.post<{ data: Cliente }>(
      `${API_URL}/clientes`,
      cliente
    )
    return data.data
  },

  /**
   * Actualizar cliente existente
   */
  update: async (id: string, cliente: UpdateClienteDTO): Promise<Cliente> => {
    const { data } = await axios.put<{ data: Cliente }>(
      `${API_URL}/clientes/${id}`,
      cliente
    )
    return data.data
  }
}
```

---

## Ejemplos de Uso

### Ejemplo 1: Listar Clientes

```typescript
import { useEffect } from 'react'
import { useClienteStore } from '../stores/clienteStore'

function ClientesPage() {
  const { clientes, loading, error, fetchClientes } = useClienteStore()

  useEffect(() => {
    fetchClientes()
  }, [])

  if (loading) return <div>Cargando...</div>
  if (error) return <div>Error: {error}</div>

  return (
    <div>
      {clientes.map(cliente => (
        <div key={cliente.id}>
          <h3>{cliente.nombre}</h3>
          <p>{cliente.telefono}</p>
        </div>
      ))}
    </div>
  )
}
```

### Ejemplo 2: Buscar Clientes

```typescript
import { useState } from 'react'
import { clientesAPI } from '../api/clientes.api'

function ClienteSearch() {
  const [search, setSearch] = useState('')
  const [results, setResults] = useState<Cliente[]>([])

  const handleSearch = async (query: string) => {
    setSearch(query)
    if (query.length >= 2) {
      const clientes = await clientesAPI.getAll({ q: query, limit: 10 })
      setResults(clientes)
    } else {
      setResults([])
    }
  }

  return (
    <div>
      <input
        value={search}
        onChange={(e) => handleSearch(e.target.value)}
        placeholder="Buscar clientes..."
      />
      <ul>
        {results.map(cliente => (
          <li key={cliente.id}>{cliente.nombre}</li>
        ))}
      </ul>
    </div>
  )
}
```

### Ejemplo 3: Crear Cliente

```typescript
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { toast } from 'sonner'
import { clientesAPI } from '../api/clientes.api'

const clienteSchema = z.object({
  nombre: z.string().min(1, 'Nombre requerido'),
  email: z.string().email('Email inv·lido').optional().or(z.literal('')),
  telefono: z.string().min(1, 'TelÈfono requerido'),
  direccion: z.string().optional()
})

type FormData = z.infer<typeof clienteSchema>

function ClienteForm() {
  const { register, handleSubmit, formState: { errors } } = useForm<FormData>({
    resolver: zodResolver(clienteSchema)
  })

  const onSubmit = async (data: FormData) => {
    try {
      const cliente = await clientesAPI.create(data)
      toast.success('Cliente creado exitosamente')
      console.log('Cliente creado:', cliente)
    } catch (error) {
      toast.error('Error al crear cliente')
      console.error(error)
    }
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)}>
      <input {...register('nombre')} placeholder="Nombre" />
      {errors.nombre && <span>{errors.nombre.message}</span>}

      <input {...register('email')} placeholder="Email" />
      {errors.email && <span>{errors.email.message}</span>}

      <input {...register('telefono')} placeholder="TelÈfono" />
      {errors.telefono && <span>{errors.telefono.message}</span>}

      <button type="submit">Crear Cliente</button>
    </form>
  )
}
```

### Ejemplo 4: Actualizar Cliente

```typescript
import { useParams, useNavigate } from 'react-router-dom'
import { clientesAPI } from '../api/clientes.api'

function EditClientePage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()

  const handleUpdate = async (data: UpdateClienteDTO) => {
    try {
      await clientesAPI.update(id!, data)
      toast.success('Cliente actualizado')
      navigate(`/clientes/${id}`)
    } catch (error) {
      toast.error('Error al actualizar')
    }
  }

  return <ClienteForm onSubmit={handleUpdate} clienteId={id} />
}
```

---

## Manejo de Errores

### Errores Comunes y Soluciones

```typescript
import axios from 'axios'
import { toast } from 'sonner'

try {
  const cliente = await clientesAPI.create(data)
  toast.success('Cliente creado')
} catch (error) {
  if (axios.isAxiosError(error)) {
    const apiError = error.response?.data?.error

    switch (apiError?.code) {
      case 'VALIDATION_ERROR':
        // Mostrar errores de validaciÛn
        if (apiError.details) {
          Object.entries(apiError.details).forEach(([field, errors]) => {
            toast.error(`${field}: ${errors.join(', ')}`)
          })
        }
        break

      case 'CLIENTE_NOT_FOUND':
        toast.error('Cliente no encontrado')
        navigate('/clientes')
        break

      case 'NETWORK_ERROR':
        toast.error('Error de conexiÛn. Verifica tu internet.')
        break

      default:
        toast.error(apiError?.message || 'Error inesperado')
    }
  }
}
```

---

## = Enlaces Relacionados

- [ê IntegraciÛn con Backend](../07-integracion-backend.md)
- [í API de Cotizaciones](./cotizaciones.md)
- [í API de Precios](./precios.md)
- [ë Õndice General](../README.md)
