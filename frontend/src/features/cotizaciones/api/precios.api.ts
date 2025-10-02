import { apiClient } from '@/lib/api/client';
import type {
  IPrecioVidrio,
  IPrecioSeparador,
  IPrecioPulido,
  IPrecioSello,
} from '@/types';

export const preciosApi = {
  /**
   * Obtener todos los vidrios activos
   */
  getVidrios: async (): Promise<IPrecioVidrio[]> => {
    const { data } = await apiClient.get<IPrecioVidrio[]>('/precios/vidrios');
    return data;
  },

  /**
   * Obtener todos los separadores activos
   */
  getSeparadores: async (): Promise<IPrecioSeparador[]> => {
    const { data } = await apiClient.get<IPrecioSeparador[]>('/precios/separadores');
    return data;
  },

  /**
   * Obtener todos los pulidos activos
   */
  getPulidos: async (): Promise<IPrecioPulido[]> => {
    const { data } = await apiClient.get<IPrecioPulido[]>('/precios/pulidos');
    return data;
  },

  /**
   * Obtener todos los sellos activos
   */
  getSellos: async (): Promise<IPrecioSello[]> => {
    const { data } = await apiClient.get<IPrecioSello[]>('/precios/sellos');
    return data;
  },
};
