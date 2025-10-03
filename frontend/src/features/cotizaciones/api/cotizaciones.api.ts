import { apiClient } from '@/lib/api/client';
import type { ICotizacion } from '@/types';
import type { CotizacionFilters, CotizacionFormData } from '../types/schemas';

interface CotizacionesResponse {
  data: ICotizacion[];
  total: number;
  limit: number;
  offset: number;
}

export const cotizacionesApi = {
  /**
   * Obtener lista de cotizaciones con filtros opcionales
   */
  getAll: async (filters?: CotizacionFilters): Promise<ICotizacion[]> => {
    const params = new URLSearchParams();

    if (filters?.cliente_id) params.append('cliente_id', filters.cliente_id);
    if (filters?.estado) params.append('estado', filters.estado);
    if (filters?.limit) params.append('limit', filters.limit.toString());
    if (filters?.offset) params.append('offset', filters.offset.toString());

    const { data } = await apiClient.get<CotizacionesResponse>(
      `/cotizaciones?${params.toString()}`
    );
    return data.data;
  },

  /**
   * Obtener cotización por ID
   */
  getById: async (id: string): Promise<ICotizacion> => {
    const { data } = await apiClient.get<ICotizacion>(`/cotizaciones/${id}`);
    return data;
  },

  /**
   * Crear nueva cotización
   * El backend calcula automáticamente los costos
   */
  create: async (cotizacion: CotizacionFormData): Promise<ICotizacion> => {
    const { data } = await apiClient.post<ICotizacion>('/cotizaciones', cotizacion);
    return data;
  },
};
