import { z } from 'zod';

/**
 * Schema Zod para validación de formulario de Cliente
 */
export const clienteSchema = z.object({
  nombre: z
    .string()
    .min(1, 'Nombre es requerido')
    .max(255, 'Nombre no puede exceder 255 caracteres'),

  email: z
    .string()
    .min(1, 'Email es requerido')
    .email('Email inválido')
    .max(255, 'Email no puede exceder 255 caracteres'),

  telefono: z
    .string()
    .max(20, 'Teléfono no puede exceder 20 caracteres')
    .optional()
    .or(z.literal('')), // Permite string vacío

  empresa: z
    .string()
    .max(255, 'Empresa no puede exceder 255 caracteres')
    .optional()
    .or(z.literal('')), // Permite string vacío
});

/**
 * Tipo inferido del schema para TypeScript
 */
export type ClienteFormData = z.infer<typeof clienteSchema>;

/**
 * Filtros para listado de clientes
 */
export interface ClienteFilters {
  q?: string;        // Búsqueda por nombre, email o empresa
  limit?: number;    // Límite de resultados
  offset?: number;   // Offset para paginación
}
