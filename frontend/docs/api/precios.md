# API de Precios

> **=Õ Base URL:** `/api/v1/precios`
> **= Auth:** No (prÛximamente con Supabase Auth)
> **† Solo lectura:** Esta API solo permite operaciones GET

---

## Endpoints

### `GET /precios/vidrios`

Obtiene lista de vidrios activos.

**Respuesta (200):**

```json
{
  "data": [
    {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "nombre": "Float Incoloro",
      "tipo": "float",
      "espesor_mm": 6,
      "precio_m2": 5000.00,
      "activo": true
    }
  ]
}
```

---

### `GET /precios/separadores`

Obtiene lista de separadores activos.

**Respuesta (200):**

```json
{
  "data": [
    {
      "id": "abc-def-123",
      "nombre": "Aluminio",
      "espesor_mm": 12,
      "precio_ml": 300.00,
      "activo": true
    }
  ]
}
```

---

### `GET /precios/pulidos`

Obtiene lista de pulidos activos.

**Respuesta (200):**

```json
{
  "data": [
    {
      "id": "pulido-123",
      "nombre": "Pulido Plano",
      "tipo": "plano",
      "precio_ml": 200.00,
      "activo": true
    }
  ]
}
```

---

### `GET /precios/sellos`

Obtiene lista de sellos activos.

**Respuesta (200):**

```json
{
  "data": [
    {
      "id": "sello-123",
      "nombre": "Sello Primario",
      "tipo": "primario",
      "precio_ml": 150.00,
      "activo": true
    }
  ]
}
```

---

## Tipos TypeScript

```typescript
// features/precios/types/precio.types.ts

export interface Vidrio {
  id: string
  nombre: string
  tipo: string
  espesor_mm: number
  precio_m2: number
  activo: boolean
}

export interface Separador {
  id: string
  nombre: string
  espesor_mm: number
  precio_ml: number
  activo: boolean
}

export interface Pulido {
  id: string
  nombre: string
  tipo: string
  precio_ml: number
  activo: boolean
}

export interface Sello {
  id: string
  nombre: string
  tipo: string
  precio_ml: number
  activo: boolean
}
```

---

## MÛdulo API

```typescript
// features/precios/api/precios.api.ts

import axios from 'axios'
import type { Vidrio, Separador, Pulido, Sello } from '../types'

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1'

export const preciosAPI = {
  getVidrios: async (): Promise<Vidrio[]> => {
    const { data } = await axios.get<{ data: Vidrio[] }>(
      `${API_URL}/precios/vidrios`
    )
    return data.data
  },

  getSeparadores: async (): Promise<Separador[]> => {
    const { data } = await axios.get<{ data: Separador[] }>(
      `${API_URL}/precios/separadores`
    )
    return data.data
  },

  getPulidos: async (): Promise<Pulido[]> => {
    const { data } = await axios.get<{ data: Pulido[] }>(
      `${API_URL}/precios/pulidos`
    )
    return data.data
  },

  getSellos: async (): Promise<Sello[]> => {
    const { data } = await axios.get<{ data: Sello[] }>(
      `${API_URL}/precios/sellos`
    )
    return data.data
  }
}
```

---

## Ejemplo de Uso

```typescript
import { useEffect } from 'react'
import { usePrecioStore } from '../stores/precioStore'

function CotizacionForm() {
  const {
    vidrios,
    separadores,
    pulidos,
    sellos,
    loading,
    fetchAllPrecios
  } = usePrecioStore()

  useEffect(() => {
    fetchAllPrecios()
  }, [])

  if (loading) return <div>Cargando precios...</div>

  return (
    <form>
      <select name="vidrio_id">
        <option value="">Selecciona vidrio</option>
        {vidrios.map(v => (
          <option key={v.id} value={v.id}>
            {v.nombre} - {v.espesor_mm}mm - ${v.precio_m2}/m≤
          </option>
        ))}
      </select>

      <select name="separador_id">
        <option value="">Selecciona separador</option>
        {separadores.map(s => (
          <option key={s.id} value={s.id}>
            {s.nombre} - {s.espesor_mm}mm - ${s.precio_ml}/ml
          </option>
        ))}
      </select>

      {/* Pulidos y Sellos similar */}
    </form>
  )
}
```

---

## Store de Precios (Zustand)

```typescript
// features/precios/stores/precioStore.ts

import { create } from 'zustand'
import { preciosAPI } from '../api/precios.api'
import type { Vidrio, Separador, Pulido, Sello } from '../types'

interface PrecioState {
  vidrios: Vidrio[]
  separadores: Separador[]
  pulidos: Pulido[]
  sellos: Sello[]
  loading: boolean
  error: string | null

  fetchVidrios: () => Promise<void>
  fetchSeparadores: () => Promise<void>
  fetchPulidos: () => Promise<void>
  fetchSellos: () => Promise<void>
  fetchAllPrecios: () => Promise<void>
}

export const usePrecioStore = create<PrecioState>((set) => ({
  vidrios: [],
  separadores: [],
  pulidos: [],
  sellos: [],
  loading: false,
  error: null,

  fetchVidrios: async () => {
    set({ loading: true })
    try {
      const vidrios = await preciosAPI.getVidrios()
      set({ vidrios, loading: false })
    } catch (error) {
      set({ error: 'Error al cargar vidrios', loading: false })
    }
  },

  fetchSeparadores: async () => {
    const separadores = await preciosAPI.getSeparadores()
    set({ separadores })
  },

  fetchPulidos: async () => {
    const pulidos = await preciosAPI.getPulidos()
    set({ pulidos })
  },

  fetchSellos: async () => {
    const sellos = await preciosAPI.getSellos()
    set({ sellos })
  },

  fetchAllPrecios: async () => {
    set({ loading: true, error: null })
    try {
      const [vidrios, separadores, pulidos, sellos] = await Promise.all([
        preciosAPI.getVidrios(),
        preciosAPI.getSeparadores(),
        preciosAPI.getPulidos(),
        preciosAPI.getSellos()
      ])
      set({
        vidrios,
        separadores,
        pulidos,
        sellos,
        loading: false
      })
    } catch (error) {
      set({ error: 'Error al cargar precios', loading: false })
    }
  }
}))
```

---

## =› Notas

- **Solo lectura:** No hay endpoints POST/PUT/DELETE (gestiÛn de precios se hace por admin)
- **Activos ˙nicamente:** La API solo retorna precios con `activo: true`
- **Cache recomendado:** Los precios cambian poco, considera cachear con React Query
- **Llamada inicial:** Cargar todos los precios al inicio de la app

---

## = Enlaces Relacionados

- [ê API de Cotizaciones](./cotizaciones.md)
- [ê API de Clientes](./clientes.md)
- [ë IntegraciÛn Backend](../07-integracion-backend.md)
