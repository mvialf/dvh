import { useState } from 'react';
import type { ICotizacion } from '@/types';
import type { CotizacionFormData } from '../types/schemas';
import { cotizacionesApi } from '../api/cotizaciones.api';

export function useCreateCotizacion() {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [data, setData] = useState<ICotizacion | null>(null);

  const createCotizacion = async (cotizacion: CotizacionFormData): Promise<ICotizacion> => {
    try {
      setLoading(true);
      setError(null);
      const newCotizacion = await cotizacionesApi.create(cotizacion);
      setData(newCotizacion);
      return newCotizacion;
    } catch (err) {
      const errorMsg = err instanceof Error ? err.message : 'Error al crear cotización';
      setError(errorMsg);
      console.error('Error creating cotizacion:', err);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  return {
    createCotizacion,
    loading,
    error,
    data,
  };
}
