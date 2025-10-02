# Features, Componentes e Integración API

Documentación consolidada de features, componentes shadcn/ui e integración con el backend.

---

## 📦 Módulo 1: Clientes

### **Componentes Principales**

#### **ClientesList.tsx**
```tsx
import { ICliente } from '@/types';
import { Table, TableHeader, TableBody, TableRow, TableHead, TableCell } from '@/components/ui/table';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Plus, Search } from 'lucide-react';
import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { formatDateShort } from '@/lib/utils/format';

interface ClientesListProps {
  clientes: ICliente[];
  onSearch: (query: string) => void;
}

export function ClientesList({ clientes, onSearch }: ClientesListProps) {
  const [searchQuery, setSearchQuery] = useState('');
  const navigate = useNavigate();

  const handleSearch = (value: string) => {
    setSearchQuery(value);
    onSearch(value);
  };

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2 flex-1 max-w-sm">
          <Input
            placeholder="Buscar clientes..."
            value={searchQuery}
            onChange={(e) => handleSearch(e.target.value)}
            className="flex-1"
          />
          <Search className="h-4 w-4 text-muted-foreground" />
        </div>
        <Button onClick={() => navigate('/clientes/nuevo')}>
          <Plus className="h-4 w-4 mr-2" />
          Nuevo Cliente
        </Button>
      </div>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Nombre</TableHead>
            <TableHead>Email</TableHead>
            <TableHead>Teléfono</TableHead>
            <TableHead>Empresa</TableHead>
            <TableHead>Fecha Creación</TableHead>
            <TableHead>Acciones</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {clientes.map((cliente) => (
            <TableRow
              key={cliente.id}
              className="cursor-pointer hover:bg-muted/50"
              onClick={() => navigate(`/clientes/${cliente.id}`)}
            >
              <TableCell className="font-medium">{cliente.nombre}</TableCell>
              <TableCell>{cliente.email}</TableCell>
              <TableCell>{cliente.telefono || '-'}</TableCell>
              <TableCell>{cliente.empresa || '-'}</TableCell>
              <TableCell>{formatDateShort(cliente.created_at)}</TableCell>
              <TableCell>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={(e) => {
                    e.stopPropagation();
                    navigate(`/clientes/${cliente.id}/editar`);
                  }}
                >
                  Editar
                </Button>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
```

#### **ClienteForm.tsx** - Ver ejemplo en arquitectura (02-arquitectura.md)

### **Custom Hooks**

```typescript
// features/clientes/hooks/useClientes.ts - Ver ejemplo en arquitectura

// features/clientes/hooks/useClienteSearch.ts
import { useState, useEffect } from 'react';
import { useDebounce } from '@/hooks/useDebounce';
import { useClientes } from './useClientes';

export function useClienteSearch() {
  const [search, setSearch] = useState('');
  const debouncedSearch = useDebounce(search, 300);
  const { data, loading, error } = useClientes({ q: debouncedSearch });

  return {
    clientes: data,
    loading,
    error,
    search,
    setSearch,
  };
}
```

### **API Integration**

```typescript
// features/clientes/api/clientes.api.ts
import { apiClient } from '@/lib/api/client';
import { ICliente, IApiError } from '@/types';

export const clientesApi = {
  getAll: async (filters?: {
    q?: string;
    limit?: number;
    offset?: number;
  }): Promise<ICliente[]> => {
    const params = new URLSearchParams();
    if (filters?.q) params.append('q', filters.q);
    if (filters?.limit) params.append('limit', filters.limit.toString());
    if (filters?.offset) params.append('offset', filters.offset.toString());

    const { data } = await apiClient.get(`/clientes?${params}`);
    return data;
  },

  getById: async (id: string): Promise<ICliente> => {
    const { data } = await apiClient.get(`/clientes/${id}`);
    return data;
  },

  create: async (
    cliente: Omit<ICliente, 'id' | 'created_at' | 'updated_at'>
  ): Promise<ICliente> => {
    const { data } = await apiClient.post('/clientes', cliente);
    return data;
  },

  update: async (id: string, cliente: Partial<ICliente>): Promise<ICliente> => {
    const { data } = await apiClient.put(`/clientes/${id}`, cliente);
    return data;
  },
};
```

---

## 📋 Módulo 2: Cotizaciones

### **Componentes Wizard (Multi-Paso)**

#### **CotizacionWizard/index.tsx**
```tsx
import { useState } from 'react';
import { Card, CardContent } from '@/components/ui/card';
import { Progress } from '@/components/ui/progress';
import { Step1Cliente } from './Step1Cliente';
import { Step2Dimensiones } from './Step2Dimensiones';
import { Step3Materiales } from './Step3Materiales';
import { Step4Resumen } from './Step4Resumen';

interface CotizacionData {
  cliente_id: string;
  ancho_mm: number;
  alto_mm: number;
  vidrio_1_id: string;
  vidrio_2_id: string;
  separador_id: string;
  pulido_id: string;
  sello_primario_id: string;
  sello_secundario_id: string;
  notas: string;
}

const STEPS = [
  { title: 'Cliente', description: 'Seleccionar o crear cliente' },
  { title: 'Dimensiones', description: 'Especificar medidas del DVH' },
  { title: 'Materiales', description: 'Seleccionar vidrios y accesorios' },
  { title: 'Resumen', description: 'Confirmar y crear cotización' },
];

export function CotizacionWizard() {
  const [currentStep, setCurrentStep] = useState(0);
  const [formData, setFormData] = useState<Partial<CotizacionData>>({});

  const progress = ((currentStep + 1) / STEPS.length) * 100;

  const handleNext = (data: Partial<CotizacionData>) => {
    setFormData({ ...formData, ...data });
    setCurrentStep((prev) => Math.min(prev + 1, STEPS.length - 1));
  };

  const handleBack = () => {
    setCurrentStep((prev) => Math.max(prev - 1, 0));
  };

  return (
    <div className="max-w-4xl mx-auto space-y-6">
      {/* Progress Bar */}
      <div>
        <div className="flex justify-between mb-2">
          {STEPS.map((step, index) => (
            <div
              key={index}
              className={`text-sm ${
                index <= currentStep ? 'text-primary font-semibold' : 'text-muted-foreground'
              }`}
            >
              {step.title}
            </div>
          ))}
        </div>
        <Progress value={progress} className="h-2" />
      </div>

      {/* Step Content */}
      <Card>
        <CardContent className="pt-6">
          {currentStep === 0 && (
            <Step1Cliente
              initialData={formData}
              onNext={handleNext}
            />
          )}
          {currentStep === 1 && (
            <Step2Dimensiones
              initialData={formData}
              onNext={handleNext}
              onBack={handleBack}
            />
          )}
          {currentStep === 2 && (
            <Step3Materiales
              initialData={formData}
              onNext={handleNext}
              onBack={handleBack}
            />
          )}
          {currentStep === 3 && (
            <Step4Resumen
              data={formData as CotizacionData}
              onBack={handleBack}
            />
          )}
        </CardContent>
      </Card>
    </div>
  );
}
```

#### **Step3Materiales.tsx** - Ejemplo de Selección de Materiales
```tsx
import { useForm } from 'react-hook-form';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Button } from '@/components/ui/button';
import { Form, FormField, FormItem, FormLabel, FormControl } from '@/components/ui/form';
import { usePrecios } from '@/features/cotizaciones/hooks/usePrecios';
import { formatCurrency } from '@/lib/utils/format';

interface Step3Props {
  initialData: any;
  onNext: (data: any) => void;
  onBack: () => void;
}

export function Step3Materiales({ initialData, onNext, onBack }: Step3Props) {
  const { vidrios, separadores, pulidos, sellos, loading } = usePrecios();

  const form = useForm({
    defaultValues: {
      vidrio_1_id: initialData.vidrio_1_id || '',
      vidrio_2_id: initialData.vidrio_2_id || '',
      separador_id: initialData.separador_id || '',
      pulido_id: initialData.pulido_id || '',
      sello_primario_id: initialData.sello_primario_id || '',
      sello_secundario_id: initialData.sello_secundario_id || '',
    },
  });

  if (loading) return <div>Cargando precios...</div>;

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onNext)} className="space-y-6">
        <div className="grid grid-cols-2 gap-4">
          {/* Vidrio 1 */}
          <FormField
            control={form.control}
            name="vidrio_1_id"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Vidrio 1 *</FormLabel>
                <Select onValueChange={field.onChange} defaultValue={field.value}>
                  <FormControl>
                    <SelectTrigger>
                      <SelectValue placeholder="Seleccionar vidrio" />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    {vidrios?.map((vidrio) => (
                      <SelectItem key={vidrio.id} value={vidrio.id}>
                        {vidrio.tipo_vidrio} {vidrio.grosor_mm}mm - {formatCurrency(vidrio.precio_m2)}/m²
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </FormItem>
            )}
          />

          {/* Vidrio 2 */}
          <FormField
            control={form.control}
            name="vidrio_2_id"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Vidrio 2 *</FormLabel>
                <Select onValueChange={field.onChange} defaultValue={field.value}>
                  <FormControl>
                    <SelectTrigger>
                      <SelectValue placeholder="Seleccionar vidrio" />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    {vidrios?.map((vidrio) => (
                      <SelectItem key={vidrio.id} value={vidrio.id}>
                        {vidrio.tipo_vidrio} {vidrio.grosor_mm}mm - {formatCurrency(vidrio.precio_m2)}/m²
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </FormItem>
            )}
          />

          {/* Resto de selects similarmente... */}
        </div>

        <div className="flex justify-between pt-4">
          <Button type="button" variant="outline" onClick={onBack}>
            Atrás
          </Button>
          <Button type="submit">
            Siguiente
          </Button>
        </div>
      </form>
    </Form>
  );
}
```

---

## 🎨 Componentes shadcn/ui Utilizados

### **Instalación y Uso**

```bash
# Componentes ya instalados en setup inicial
npx shadcn@latest add button input label card form table dialog select toast separator tabs

# Componentes adicionales que podrías necesitar
npx shadcn@latest add badge dropdown-menu popover alert
```

### **Componentes Clave por Feature**

| Feature | Componentes shadcn/ui |
|---------|----------------------|
| **Clientes** | Table, Button, Input, Card, Form, Dialog |
| **Cotizaciones** | Form, Select, Card, Separator, Tabs, Button |
| **Wizard** | Progress (custom), Card, Button, Separator |
| **General** | Toast (notifications), Alert (errors) |

### **Ejemplo: Toast para Notificaciones**

```typescript
// hooks/useToast.ts (ya viene con shadcn)
import { useToast as useToastShadcn } from '@/components/ui/use-toast';

export function useToast() {
  const { toast } = useToastShadcn();

  const showSuccess = (message: string) => {
    toast({
      title: 'Éxito',
      description: message,
      variant: 'default',
    });
  };

  const showError = (message: string) => {
    toast({
      title: 'Error',
      description: message,
      variant: 'destructive',
    });
  };

  return { showSuccess, showError, toast };
}

// Uso en componentes
import { useToast } from '@/hooks/useToast';

function ClienteForm() {
  const { showSuccess, showError } = useToast();
  const { createCliente } = useCreateCliente();

  const handleSubmit = async (data) => {
    try {
      await createCliente(data);
      showSuccess('Cliente creado exitosamente');
    } catch (error) {
      showError('Error al crear cliente');
    }
  };

  // ...
}
```

---

## 🔌 Integración Completa con Backend

### **Estructura de Comunicación**

```
Frontend Component
       ↓
  Custom Hook
       ↓
   API Layer (*.api.ts)
       ↓
  Axios Client (apiClient)
       ↓
Backend API (http://localhost:8080/api/v1)
```

### **Manejo de Errores Centralizado**

```typescript
// lib/api/client.ts
import axios from 'axios';
import { IApiError } from '@/types';

export const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_URL,
  headers: { 'Content-Type': 'application/json' },
});

// Response interceptor con manejo de errores
apiClient.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response) {
      // Error de la API (4xx, 5xx)
      const apiError: IApiError = error.response.data;

      // Logging estructurado
      console.error('[API Error]', {
        status: error.response.status,
        codigo: apiError.codigo,
        mensaje: apiError.mensaje,
        url: error.config.url,
      });

      // Transformar error para que sea más amigable
      throw new Error(apiError.mensaje || 'Error en la petición');
    } else if (error.request) {
      // Request hecho pero sin respuesta
      console.error('[Network Error]', error.request);
      throw new Error('No se pudo conectar con el servidor');
    } else {
      // Error en setup
      console.error('[Request Setup Error]', error.message);
      throw new Error('Error al configurar la petición');
    }
  }
);
```

### **Loading States y Error Handling**

```tsx
// Patrón completo en una página
import { useClientes } from '@/features/clientes/hooks/useClientes';
import { ClientesList } from '@/features/clientes/components/ClientesList';
import { LoadingSpinner } from '@/components/shared/LoadingSpinner';
import { ErrorMessage } from '@/components/shared/ErrorMessage';

export function ClientesPage() {
  const { data, loading, error, refetch } = useClientes();

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <LoadingSpinner />
      </div>
    );
  }

  if (error) {
    return (
      <ErrorMessage
        title="Error al cargar clientes"
        message={error.message}
        onRetry={refetch}
      />
    );
  }

  if (data.length === 0) {
    return (
      <EmptyState
        title="No hay clientes"
        description="Comienza creando tu primer cliente"
        action={{
          label: 'Nuevo Cliente',
          onClick: () => navigate('/clientes/nuevo'),
        }}
      />
    );
  }

  return <ClientesList clientes={data} />;
}
```

---

## 📝 Formularios con Validación

### **Esquemas Zod Reutilizables**

```typescript
// features/clientes/types/schemas.ts
import { z } from 'zod';

export const clienteSchema = z.object({
  nombre: z.string()
    .min(1, 'Nombre es requerido')
    .max(100, 'Nombre muy largo'),
  email: z.string()
    .email('Email inválido')
    .or(z.literal('')),
  telefono: z.string()
    .regex(/^[\d\s\+\-\(\)]+$/, 'Teléfono inválido')
    .optional()
    .or(z.literal('')),
  empresa: z.string()
    .max(100, 'Nombre de empresa muy largo')
    .optional(),
});

export type ClienteFormData = z.infer<typeof clienteSchema>;
```

```typescript
// features/cotizaciones/types/schemas.ts
import { z } from 'zod';

export const dimensionesSchema = z.object({
  ancho_mm: z.number()
    .min(200, 'Ancho mínimo 200mm')
    .max(3000, 'Ancho máximo 3000mm'),
  alto_mm: z.number()
    .min(200, 'Alto mínimo 200mm')
    .max(3000, 'Alto máximo 3000mm'),
});

export const cotizacionSchema = z.object({
  cliente_id: z.string().uuid('Cliente inválido'),
  ancho_mm: z.number().min(200).max(3000),
  alto_mm: z.number().min(200).max(3000),
  vidrio_1_id: z.string().uuid(),
  vidrio_2_id: z.string().uuid(),
  separador_id: z.string().uuid(),
  pulido_id: z.string().uuid(),
  sello_primario_id: z.string().uuid(),
  sello_secundario_id: z.string().uuid(),
  notas: z.string().max(500).optional(),
});
```

---

## 🎯 Próximo Paso

Continúa con [06-roadmap.md](06-roadmap.md) para ver el plan de implementación paso a paso.
