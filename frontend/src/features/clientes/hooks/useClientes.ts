import { useState, useEffect } from 'react';
import type { ICliente } from '@/types';
import { clientesApi } from '../api/clientes.api';
import type { ClienteFilters } from '../types/schemas';

interface UseClientesState {
  clientes: ICliente[];
  loading: boolean;
  error: string | null;
  refetch: () => void;
}

/**
 * Hook para obtener lista de clientes con filtros opcionales
 */
export function useClientes(filters?: ClienteFilters): UseClientesState {
  const [clientes, setClientes] = useState<ICliente[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [refetchTrigger, setRefetchTrigger] = useState(0);

  useEffect(() => {
    const fetchClientes = async () => {
      try {
        setLoading(true);
        setError(null);
        const data = await clientesApi.getAll(filters);
        setClientes(data);
      } catch (err) {
        setError(
          err instanceof Error ? err.message : 'Error al cargar clientes'
        );
      } finally {
        setLoading(false);
      }
    };

    fetchClientes();
  }, [filters?.q, filters?.limit, filters?.offset, refetchTrigger]);

  const refetch = () => setRefetchTrigger((prev) => prev + 1);

  return { clientes, loading, error, refetch };
}
