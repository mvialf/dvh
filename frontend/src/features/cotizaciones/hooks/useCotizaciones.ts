import { useState, useEffect } from 'react';
import type { ICotizacion } from '@/types';
import type { CotizacionFilters } from '../types/schemas';
import { cotizacionesApi } from '../api/cotizaciones.api';

export function useCotizaciones(filters?: CotizacionFilters) {
  const [data, setData] = useState<ICotizacion[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchCotizaciones = async () => {
    try {
      setLoading(true);
      setError(null);
      const cotizaciones = await cotizacionesApi.getAll(filters);
      // Validación defensiva: asegurar que siempre sea un array
      setData(Array.isArray(cotizaciones) ? cotizaciones : []);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error al cargar cotizaciones');
      setData([]); // Mantener array vacío en caso de error
      console.error('Error fetching cotizaciones:', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchCotizaciones();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [filters?.cliente_id, filters?.estado, filters?.limit, filters?.offset]);

  return {
    data,
    loading,
    error,
    refetch: fetchCotizaciones,
  };
}
