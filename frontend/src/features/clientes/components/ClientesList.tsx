import { useNavigate } from 'react-router-dom';
import { Edit, Eye, Search } from 'lucide-react';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { LoadingSpinner } from '@/components/shared/LoadingSpinner';
import { ErrorMessage } from '@/components/shared/ErrorMessage';
import { EmptyState } from '@/components/shared/EmptyState';
import { useClienteSearch } from '../hooks';
import { formatDate } from '@/lib/utils/format';

/**
 * Lista de clientes con búsqueda en tiempo real
 */
export function ClientesList() {
  const navigate = useNavigate();
  const { clientes, loading, error, searchTerm, setSearchTerm, refetch } =
    useClienteSearch();

  if (error) {
    return <ErrorMessage message={error} onRetry={refetch} />;
  }

  if (loading) {
    return <LoadingSpinner />;
  }

  return (
    <div className="space-y-4">
      {/* Search bar */}
      <div className="flex items-center gap-2">
        <div className="relative flex-1">
          <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
          <Input
            placeholder="Buscar por nombre, email o empresa..."
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            className="pl-10"
          />
        </div>
        <Button onClick={() => navigate('/clientes/nuevo')}>
          Nuevo Cliente
        </Button>
      </div>

      {/* Table */}
      {clientes.length === 0 ? (
        <EmptyState
          title="No hay clientes"
          description={
            searchTerm
              ? 'No se encontraron clientes con ese criterio de búsqueda'
              : 'Aún no has registrado ningún cliente'
          }
          action={
            !searchTerm
              ? {
                  label: 'Crear Primer Cliente',
                  onClick: () => navigate('/clientes/nuevo'),
                }
              : undefined
          }
        />
      ) : (
        <div className="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Nombre</TableHead>
                <TableHead>Email</TableHead>
                <TableHead>Teléfono</TableHead>
                <TableHead>Empresa</TableHead>
                <TableHead>Fecha Registro</TableHead>
                <TableHead className="text-right">Acciones</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {clientes.map((cliente) => (
                <TableRow key={cliente.id}>
                  <TableCell className="font-medium">{cliente.nombre}</TableCell>
                  <TableCell>{cliente.email}</TableCell>
                  <TableCell>{cliente.telefono || '-'}</TableCell>
                  <TableCell>{cliente.empresa || '-'}</TableCell>
                  <TableCell>{formatDate(cliente.created_at)}</TableCell>
                  <TableCell className="text-right">
                    <div className="flex justify-end gap-2">
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => navigate(`/clientes/${cliente.id}`)}
                      >
                        <Eye className="h-4 w-4" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => navigate(`/clientes/${cliente.id}/editar`)}
                      >
                        <Edit className="h-4 w-4" />
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}

      {/* Results count */}
      {clientes.length > 0 && (
        <p className="text-sm text-muted-foreground">
          Mostrando {clientes.length} cliente{clientes.length !== 1 ? 's' : ''}
        </p>
      )}
    </div>
  );
}
