import { useNavigate } from 'react-router-dom';
import type { ICotizacion } from '@/types';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Plus, Eye } from 'lucide-react';
import { formatCurrency, formatDateShort } from '@/lib/utils/format';
import { EmptyState } from '@/components/shared/EmptyState';

interface CotizacionesListProps {
  cotizaciones: ICotizacion[];
}

function getEstadoBadgeVariant(estado: ICotizacion['estado']) {
  switch (estado) {
    case 'aprobada':
      return 'default'; // Verde
    case 'rechazada':
      return 'destructive'; // Rojo
    case 'borrador':
    case 'enviada':
    default:
      return 'secondary'; // Gris
  }
}

export function CotizacionesList({ cotizaciones }: CotizacionesListProps) {
  const navigate = useNavigate();

  // Validación defensiva
  if (!Array.isArray(cotizaciones) || cotizaciones.length === 0) {
    return (
      <EmptyState
        title="No hay cotizaciones"
        description="Crea tu primera cotización para comenzar"
        action={{
          label: 'Nueva Cotización',
          onClick: () => navigate('/cotizaciones/nueva'),
        }}
      />
    );
  }

  return (
    <div className="space-y-4">
      <div className="flex justify-between items-center">
        <p className="text-sm text-muted-foreground">
          {cotizaciones.length} cotización{cotizaciones.length !== 1 ? 'es' : ''}
        </p>
        <Button onClick={() => navigate('/cotizaciones/nueva')}>
          <Plus className="h-4 w-4 mr-2" />
          Nueva Cotización
        </Button>
      </div>

      <div className="border rounded-lg">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Cliente</TableHead>
              <TableHead>Dimensiones</TableHead>
              <TableHead>Estado</TableHead>
              <TableHead className="text-right">Total</TableHead>
              <TableHead>Fecha</TableHead>
              <TableHead className="w-[100px]">Acciones</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {cotizaciones.map((cotizacion) => (
              <TableRow
                key={cotizacion.id}
                className="cursor-pointer hover:bg-muted/50"
                onClick={() => navigate(`/cotizaciones/${cotizacion.id}`)}
              >
                <TableCell className="font-medium">
                  {cotizacion.cliente?.nombre || 'Sin cliente'}
                </TableCell>
                <TableCell>
                  {cotizacion.dimensiones.ancho_mm}mm × {cotizacion.dimensiones.alto_mm}mm
                </TableCell>
                <TableCell>
                  <Badge variant={getEstadoBadgeVariant(cotizacion.estado)}>
                    {cotizacion.estado}
                  </Badge>
                </TableCell>
                <TableCell className="text-right font-semibold">
                  {formatCurrency(cotizacion.resumen_costos.total)}
                </TableCell>
                <TableCell className="text-muted-foreground">
                  {formatDateShort(cotizacion.created_at)}
                </TableCell>
                <TableCell>
                  <Button
                    variant="ghost"
                    size="sm"
                    onClick={(e) => {
                      e.stopPropagation();
                      navigate(`/cotizaciones/${cotizacion.id}`);
                    }}
                  >
                    <Eye className="h-4 w-4" />
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}
