import { useState } from 'react';
import type { ICotizacion } from '@/types';
import type { CotizacionFilters } from '../types/schemas';

const DEFAULT_LIMIT = 50;

export function useCotizacionFilters() {
  const [filters, setFilters] = useState<CotizacionFilters>({
    limit: DEFAULT_LIMIT,
    offset: 0,
  });

  const setClienteId = (cliente_id: string | undefined) => {
    setFilters((prev) => ({
      ...prev,
      cliente_id,
      offset: 0, // Reset pagination
    }));
  };

  const setEstado = (estado: ICotizacion['estado'] | undefined) => {
    setFilters((prev) => ({
      ...prev,
      estado,
      offset: 0, // Reset pagination
    }));
  };

  const setLimit = (limit: number) => {
    setFilters((prev) => ({
      ...prev,
      limit,
      offset: 0, // Reset pagination
    }));
  };

  const setOffset = (offset: number) => {
    setFilters((prev) => ({
      ...prev,
      offset,
    }));
  };

  const resetFilters = () => {
    setFilters({
      limit: DEFAULT_LIMIT,
      offset: 0,
    });
  };

  return {
    filters,
    setClienteId,
    setEstado,
    setLimit,
    setOffset,
    resetFilters,
  };
}
