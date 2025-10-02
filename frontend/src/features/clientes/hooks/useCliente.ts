import { useState, useEffect } from 'react';
import type { ICliente } from '@/types';
import { clientesApi } from '../api/clientes.api';

interface UseClienteState {
  cliente: ICliente | null;
  loading: boolean;
  error: string | null;
  refetch: () => void;
}

/**
 * Hook para obtener un cliente por ID
 */
export function useCliente(id: string | undefined): UseClienteState {
  const [cliente, setCliente] = useState<ICliente | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [refetchTrigger, setRefetchTrigger] = useState(0);

  useEffect(() => {
    if (!id) {
      setLoading(false);
      return;
    }

    const fetchCliente = async () => {
      try {
        setLoading(true);
        setError(null);
        const data = await clientesApi.getById(id);
        setCliente(data);
      } catch (err) {
        setError(
          err instanceof Error ? err.message : 'Error al cargar cliente'
        );
      } finally {
        setLoading(false);
      }
    };

    fetchCliente();
  }, [id, refetchTrigger]);

  const refetch = () => setRefetchTrigger((prev) => prev + 1);

  return { cliente, loading, error, refetch };
}
