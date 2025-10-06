# API de Cotizaciones

> **=Õ Base URL:** `/api/v1/cotizaciones`
> **= Auth:** No (prÛximamente con Supabase Auth)

---

## Endpoints

### `GET /cotizaciones`

Obtiene lista de cotizaciones con filtros y paginaciÛn.

**Query Parameters:**

| Par·metro | Tipo | DescripciÛn |
|-----------|------|-------------|
| `cliente_id` | UUID | Filtrar por cliente |
| `estado` | string | Filtrar por estado: "borrador", "pendiente", "aprobada", "rechazada" |
| `limit` | number | Cantidad de resultados (default: 50, max: 100) |
| `offset` | number | Offset para paginaciÛn |

**Respuesta (200):**

```json
{
  "data": [
    {
      "id": "abc-123",
      "numero": "COT-2025-001",
      "cliente": {
        "id": "cliente-id",
        "nombre": "Juan PÈrez"
      },
      "dimensiones": {
        "ancho_mm": 1200,
        "alto_mm": 800
      },
      "costos": {
        "total": 15000.50
      },
      "cantidad": 2,
      "estado": "pendiente",
      "creado_en": "2025-10-06T10:00:00Z"
    }
  ]
}
```

---

### `GET /cotizaciones/:id`

Obtiene detalle completo de una cotizaci Ûn.

**Respuesta (200):**

```json
{
  "data": {
    "id": "abc-123",
    "numero": "COT-2025-001",
    "cliente": {
      "id": "cliente-id",
      "nombre": "Juan PÈrez",
      "telefono": "+54 9 11 1234-5678"
    },
    "dimensiones": {
      "ancho_mm": 1200,
      "alto_mm": 800,
      "area_m2": 0.96,
      "perimetro_ml": 4.0
    },
    "materiales": {
      "vidrio": {
        "id": "vidrio-id",
        "nombre": "Float Incoloro",
        "espesor_mm": 6
      },
      "separador": {
        "id": "sep-id",
        "nombre": "Aluminio",
        "espesor_mm": 12
      },
      "pulido": {
        "id": "pul-id",
        "nombre": "Pulido Plano"
      },
      "sello": {
        "id": "sel-id",
        "nombre": "Sello Primario"
      }
    },
    "costos": {
      "vidrio": 4800.00,
      "separador": 1200.00,
      "pulido": 800.00,
      "sello": 600.00,
      "subtotal": 7400.00,
      "total": 14800.00
    },
    "cantidad": 2,
    "notas": "Cliente requiere entrega urgente",
    "estado": "pendiente",
    "creado_en": "2025-10-06T10:00:00Z",
    "actualizado_en": "2025-10-06T10:00:00Z"
  }
}
```

---

### `POST /cotizaciones`

Crea una nueva cotizaciÛn con c·lculo autom·tico de costos.

**Request Body:**

```json
{
  "cliente_id": "123e4567-e89b-12d3-a456-426614174000",
  "ancho_mm": 1200,
  "alto_mm": 800,
  "vidrio_id": "vidrio-uuid",
  "separador_id": "separador-uuid",
  "pulido_id": "pulido-uuid",
  "sello_id": "sello-uuid",
  "cantidad": 2,
  "notas": "Notas opcionales"
}
```

**Validaciones:**

| Campo | Regla |
|-------|-------|
| `cliente_id` | UUID v·lido, cliente debe existir |
| `ancho_mm` | Entre 300 y 3000 |
| `alto_mm` | Entre 300 y 3000 |
| `vidrio_id` | UUID v·lido, vidrio activo |
| `separador_id` | UUID v·lido, separador activo |
| `pulido_id` | UUID v·lido, pulido activo |
| `sello_id` | UUID v·lido, sello activo |
| `cantidad` | Entre 1 y 999 |
| `notas` | Opcional, max 500 caracteres |

**Respuesta (201):**

Igual que `GET /cotizaciones/:id` con la cotizaciÛn creada.

**Errores:**

- `400 VALIDATION_ERROR` - Datos inv·lidos
- `404 CLIENTE_NOT_FOUND` - Cliente no existe
- `404 PRECIO_NOT_FOUND` - Material no encontrado
- `500 DATABASE_ERROR` - Error al guardar

---

## Tipos TypeScript

```typescript
// features/cotizaciones/types/cotizacion.types.ts

export interface Cotizacion {
  id: string
  numero: string
  cliente: {
    id: string
    nombre: string
    telefono?: string
  }
  dimensiones: {
    ancho_mm: number
    alto_mm: number
    area_m2: number
    perimetro_ml: number
  }
  materiales: {
    vidrio: Material
    separador: Material
    pulido: Material
    sello: Material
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
  notas?: string
  estado: 'borrador' | 'pendiente' | 'aprobada' | 'rechazada'
  creado_en: string
  actualizado_en: string
}

export interface Material {
  id: string
  nombre: string
  espesor_mm?: number
  tipo?: string
}

export interface CreateCotizacionDTO {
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

export interface CotizacionListParams {
  cliente_id?: string
  estado?: 'borrador' | 'pendiente' | 'aprobada' | 'rechazada'
  limit?: number
  offset?: number
}
```

---

## MÛdulo API

```typescript
// features/cotizaciones/api/cotizaciones.api.ts

import axios from 'axios'
import type { Cotizacion, CreateCotizacionDTO, CotizacionListParams } from '../types'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1'

export const cotizacionesAPI = {
  getAll: async (params?: CotizacionListParams): Promise<Cotizacion[]> => {
    const { data } = await axios.get<{ data: Cotizacion[] }>(
      `${API_URL}/cotizaciones`,
      { params }
    )
    return data.data
  },

  getById: async (id: string): Promise<Cotizacion> => {
    const { data } = await axios.get<{ data: Cotizacion }>(
      `${API_URL}/cotizaciones/${id}`
    )
    return data.data
  },

  create: async (cotizacion: CreateCotizacionDTO): Promise<Cotizacion> => {
    const { data } = await axios.post<{ data: Cotizacion }>(
      `${API_URL}/cotizaciones`,
      cotizacion
    )
    return data.data
  }
}
```

---

## Ejemplo de Uso

```typescript
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { toast } from 'sonner'
import { cotizacionesAPI } from '../api/cotizaciones.api'

const cotizacionSchema = z.object({
  cliente_id: z.string().uuid(),
  ancho_mm: z.number().min(300).max(3000),
  alto_mm: z.number().min(300).max(3000),
  vidrio_id: z.string().uuid(),
  separador_id: z.string().uuid(),
  pulido_id: z.string().uuid(),
  sello_id: z.string().uuid(),
  cantidad: z.number().int().min(1).max(999),
  notas: z.string().max(500).optional()
})

type FormData = z.infer<typeof cotizacionSchema>

function NuevaCotizacionPage() {
  const [resultado, setResultado] = useState<Cotizacion | null>(null)
  const { register, handleSubmit, formState: { errors, isSubmitting } } = useForm<FormData>({
    resolver: zodResolver(cotizacionSchema)
  })

  const onSubmit = async (data: FormData) => {
    try {
      const cotizacion = await cotizacionesAPI.create(data)
      setResultado(cotizacion)
      toast.success(`CotizaciÛn ${cotizacion.numero} creada`)
    } catch (error) {
      toast.error('Error al crear cotizacion')
    }
  }

  return (
    <div>
      <form onSubmit={handleSubmit(onSubmit)}>
        {/* Form fields */}
        <button type="submit" disabled={isSubmitting}>
          Crear CotizaciÛn
        </button>
      </form>

      {resultado && (
        <div>
          <h2>CotizaciÛn: {resultado.numero}</h2>
          <p>Total: ${resultado.costos.total.toFixed(2)}</p>
        </div>
      )}
    </div>
  )
}
```

---

## = Enlaces Relacionados

- [ê API de Clientes](./clientes.md)
- [í API de Precios](./precios.md)
- [ë IntegraciÛn Backend](../07-integracion-backend.md)
