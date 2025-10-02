import { useState } from 'react';
import type { ICliente } from '@/types';
import { clientesApi } from '../api/clientes.api';
import type { ClienteFormData } from '../types/schemas';

interface UseUpdateClienteState {
  updateCliente: (id: string, data: ClienteFormData) => Promise<ICliente>;
  loading: boolean;
  error: string | null;
  data: ICliente | null;
  reset: () => void;
}

/**
 * Hook para actualizar un cliente existente
 */
export function useUpdateCliente(): UseUpdateClienteState {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [data, setData] = useState<ICliente | null>(null);

  const updateCliente = async (
    id: string,
    clienteData: ClienteFormData
  ): Promise<ICliente> => {
    try {
      setLoading(true);
      setError(null);
      const updatedCliente = await clientesApi.update(id, clienteData);
      setData(updatedCliente);
      return updatedCliente;
    } catch (err) {
      const errorMsg = err instanceof Error ? err.message : 'Error al actualizar cliente';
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

  return { updateCliente, loading, error, data, reset };
}
