import { useState } from 'react';
import type { ICliente } from '@/types';
import { clientesApi } from '../api/clientes.api';
import type { ClienteFormData } from '../types/schemas';

interface UseCreateClienteState {
  createCliente: (data: ClienteFormData) => Promise<ICliente>;
  loading: boolean;
  error: string | null;
  data: ICliente | null;
  reset: () => void;
}

/**
 * Hook para crear un nuevo cliente
 */
export function useCreateCliente(): UseCreateClienteState {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [data, setData] = useState<ICliente | null>(null);

  const createCliente = async (clienteData: ClienteFormData): Promise<ICliente> => {
    try {
      setLoading(true);
      setError(null);
      const newCliente = await clientesApi.create(clienteData);
      setData(newCliente);
      return newCliente;
    } catch (err) {
      const errorMsg = err instanceof Error ? err.message : 'Error al crear cliente';
      setError(errorMsg);
      throw err;
    } finally {
      setLoading(false);
    }
  };

  const reset = () => {
    setLoading(false);
    setError(null);
    setData(null);
  };

  return { createCliente, loading, error, data, reset };
}
