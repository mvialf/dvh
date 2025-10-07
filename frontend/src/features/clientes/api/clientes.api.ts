import { apiClient } from '@/lib/api/client';
import type { ICliente } from '@/types';
import type { ClienteFormData, ClienteFilters } from '../types/schemas';

/**
 * Respuesta del backend para listado de clientes
 */
interface ListClientesResponse {
  data: ICliente[];
  total: number;
}

/**
 * API client para el módulo de Clientes
 */
export const clientesApi = {
  /**
   * Obtener lista de clientes con filtros opcionales
   */
  getAll: async (filters?: ClienteFilters): Promise<ICliente[]> => {
    const params = new URLSearchParams();

    if (filters?.q) {
      params.append('q', filters.q);
    }
    if (filters?.limit !== undefined) {
      params.append('limit', filters.limit.toString());
    }
    if (filters?.offset !== undefined) {
      params.append('offset', filters.offset.toString());
    }

    const queryString = params.toString();
    const url = queryString ? `/clientes?${queryString}` : '/clientes';

    const response = await apiClient.get<ListClientesResponse>(url);
    // El backend retorna { data: [...], total: 10 }
    // Extraemos solo el array de clientes
    return response.data.data;
  },

  /**
   * Obtener un cliente por ID
   */
  getById: async (id: string): Promise<ICliente> => {
    const { data } = await apiClient.get<ICliente>(`/clientes/${id}`);
    return data;
  },

  /**
   * Crear un nuevo cliente
   */
  create: async (cliente: ClienteFormData): Promise<ICliente> => {
    const { data } = await apiClient.post<ICliente>('/clientes', cliente);
    return data;
  },

  /**
   * Actualizar un cliente existente
   */
  update: async (id: string, cliente: ClienteFormData): Promise<ICliente> => {
    const { data } = await apiClient.put<ICliente>(`/clientes/${id}`, cliente);
    return data;
  },
};
