import { z } from 'zod';
import type { ICotizacion } from '@/types';

// Schema para Step 1 - Selección de Cliente
export const step1ClienteSchema = z.object({
  cliente_id: z.string().uuid('Debe seleccionar un cliente'),
});

// Schema para Step 2 - Dimensiones
export const step2DimensionesSchema = z.object({
  ancho_mm: z
    .number({ message: 'Ancho es requerido' })
    .int('Debe ser un número entero')
    .min(200, 'Ancho mínimo: 200mm')
    .max(3000, 'Ancho máximo: 3000mm'),
  alto_mm: z
    .number({ message: 'Alto es requerido' })
    .int('Debe ser un número entero')
    .min(200, 'Alto mínimo: 200mm')
    .max(3000, 'Alto máximo: 3000mm'),
});

// Schema para Step 3 - Materiales
export const step3MaterialesSchema = z.object({
  vidrio_1_id: z.string().uuid('Debe seleccionar vidrio 1'),
  vidrio_2_id: z.string().uuid('Debe seleccionar vidrio 2'),
  separador_id: z.string().uuid('Debe seleccionar separador'),
  pulido_id: z.string().uuid('Debe seleccionar pulido'),
  sello_primario_id: z.string().uuid('Debe seleccionar sello primario'),
  sello_secundario_id: z.string().uuid('Debe seleccionar sello secundario'),
});

// Schema para Step 4 - Resumen (incluye notas opcionales)
export const step4ResumenSchema = z.object({
  notas: z.string().optional(),
});

// Schema completo de cotización (todos los steps combinados)
export const cotizacionFormSchema = z.object({
  cliente_id: z.string().uuid(),
  ancho_mm: z.number().int().min(200).max(3000),
  alto_mm: z.number().int().min(200).max(3000),
  vidrio_1_id: z.string().uuid(),
  vidrio_2_id: z.string().uuid(),
  separador_id: z.string().uuid(),
  pulido_id: z.string().uuid(),
  sello_primario_id: z.string().uuid(),
  sello_secundario_id: z.string().uuid(),
  notas: z.string().optional(),
});

// Tipos inferidos de los schemas
export type Step1ClienteData = z.infer<typeof step1ClienteSchema>;
export type Step2DimensionesData = z.infer<typeof step2DimensionesSchema>;
export type Step3MaterialesData = z.infer<typeof step3MaterialesSchema>;
export type Step4ResumenData = z.infer<typeof step4ResumenSchema>;
export type CotizacionFormData = z.infer<typeof cotizacionFormSchema>;

// Interface para filtros de búsqueda
export interface CotizacionFilters {
  cliente_id?: string;
  estado?: ICotizacion['estado'];
  limit?: number;
  offset?: number;
}

// Partial type para datos del wizard en progreso
export type WizardData = Partial<CotizacionFormData>;
