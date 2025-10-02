import { useState, useEffect } from 'react';
import type { ICotizacion } from '@/types';
import { cotizacionesApi } from '../api/cotizaciones.api';

export function useCotizacion(id: string | undefined) {
  const [data, setData] = useState<ICotizacion | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchCotizacion = async () => {
    if (!id) {
      setLoading(false);
      return;
    }

    try {
      setLoading(true);
      setError(null);
      const cotizacion = await cotizacionesApi.getById(id);
      setData(cotizacion);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error al cargar cotización');
      console.error('Error fetching cotizacion:', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchCotizacion();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [id]);

  return {
    data,
    loading,
    error,
    refetch: fetchCotizacion,
  };
}
