import { Button } from '@/components/ui/button';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { LoadingSpinner } from '@/components/shared/LoadingSpinner';
import { ErrorMessage } from '@/components/shared/ErrorMessage';
import { CotizacionesList } from '../components';
import { useCotizaciones, useCotizacionFilters } from '../hooks';
import type { ICotizacion } from '@/types';
import { FilterX } from 'lucide-react';

export default function CotizacionesPage() {
  const {
    filters,
    setEstado,
    resetFilters,
  } = useCotizacionFilters();

  const { data: cotizaciones, loading, error, refetch } = useCotizaciones(filters);

  const handleEstadoChange = (value: string) => {
    if (value === 'todos') {
      setEstado(undefined);
    } else {
      setEstado(value as ICotizacion['estado']);
    }
  };

  const hasFilters = filters.estado !== undefined;

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold">Cotizaciones</h1>
          <p className="text-muted-foreground">
            Gestiona las cotizaciones de DVH
          </p>
        </div>
      </div>

      {/* Filtros */}
      <div className="flex items-center gap-4">
        <div className="flex-1 max-w-xs">
          <Select
            value={filters.estado || 'todos'}
            onValueChange={handleEstadoChange}
          >
            <SelectTrigger>
              <SelectValue placeholder="Filtrar por estado..." />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="todos">Todos los estados</SelectItem>
              <SelectItem value="pendiente">Pendiente</SelectItem>
              <SelectItem value="aprobada">Aprobada</SelectItem>
              <SelectItem value="rechazada">Rechazada</SelectItem>
            </SelectContent>
          </Select>
        </div>

        {hasFilters && (
          <Button variant="outline" size="sm" onClick={resetFilters}>
            <FilterX className="h-4 w-4 mr-2" />
            Limpiar Filtros
          </Button>
        )}
      </div>

      {/* Lista */}
      {loading && <LoadingSpinner />}
      {error && <ErrorMessage message={error} onRetry={refetch} />}
      {!loading && !error && cotizaciones && (
        <CotizacionesList cotizaciones={cotizaciones} />
      )}
    </div>
  );
}
