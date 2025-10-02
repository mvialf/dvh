import { useState } from 'react';
import { useDebounce } from '@/hooks/useDebounce';
import { useClientes } from './useClientes';
import { DEFAULT_PAGE_SIZE } from '@/lib/constants';

/**
 * Hook para búsqueda de clientes con debounce
 * Combina useDebounce con useClientes para búsqueda eficiente
 */
export function useClienteSearch() {
  const [searchTerm, setSearchTerm] = useState('');
  const debouncedSearch = useDebounce(searchTerm, 300);

  const { clientes, loading, error, refetch } = useClientes({
    q: debouncedSearch || undefined,
    limit: DEFAULT_PAGE_SIZE,
  });

  return {
    clientes,
    loading,
    error,
    searchTerm,
    setSearchTerm,
    refetch,
  };
}
