import type { ICotizacion } from '@/types';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Separator } from '@/components/ui/separator';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { CostosSummary } from './CostosSummary';
import { formatCurrency, formatDate } from '@/lib/utils/format';
import { User, Ruler, Package } from 'lucide-react';

interface CotizacionDetailProps {
  cotizacion: ICotizacion;
}

function getEstadoBadgeVariant(estado: ICotizacion['estado']) {
  switch (estado) {
    case 'aprobada':
      return 'default';
    case 'rechazada':
      return 'destructive';
    case 'borrador':
    case 'enviada':
    default:
      return 'secondary';
  }
}

export function CotizacionDetail({ cotizacion }: CotizacionDetailProps) {
  const { dimensiones, materiales, resumen_costos, notas, estado, created_at } = cotizacion;
  const cliente = cotizacion.cliente;

  // Calcular área y perímetro
  const areaM2 = ((dimensiones.ancho_mm * dimensiones.alto_mm) / 1_000_000).toFixed(4);
  const perimetroMl = ((2 * (dimensiones.ancho_mm + dimensiones.alto_mm)) / 1000).toFixed(3);

  return (
    <div className="space-y-6">
      {/* Header con Estado */}
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold">Cotización #{cotizacion.id.slice(0, 8)}</h2>
          <p className="text-sm text-muted-foreground">
            Creada el {formatDate(created_at)}
          </p>
        </div>
        <Badge variant={getEstadoBadgeVariant(estado)} className="text-sm px-4 py-2">
          {estado.toUpperCase()}
        </Badge>
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        {/* Cliente */}
        <Card>
          <CardHeader>
            <CardTitle className="text-base flex items-center gap-2">
              <User className="h-4 w-4" />
              Cliente
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            {cliente && (
              <>
                <div>
                  <p className="text-sm text-muted-foreground">Nombre</p>
                  <p className="font-medium">{cliente.nombre}</p>
                </div>
                <div>
                  <p className="text-sm text-muted-foreground">Email</p>
                  <p className="font-medium">
                    <a href={`mailto:${cliente.email}`} className="hover:underline">
                      {cliente.email}
                    </a>
                  </p>
                </div>
                {cliente.telefono && (
                  <div>
                    <p className="text-sm text-muted-foreground">Teléfono</p>
                    <p className="font-medium">
                      <a href={`tel:${cliente.telefono}`} className="hover:underline">
                        {cliente.telefono}
                      </a>
                    </p>
                  </div>
                )}
                {cliente.empresa && (
                  <div>
                    <p className="text-sm text-muted-foreground">Empresa</p>
                    <p className="font-medium">{cliente.empresa}</p>
                  </div>
                )}
              </>
            )}
          </CardContent>
        </Card>

        {/* Dimensiones */}
        <Card>
          <CardHeader>
            <CardTitle className="text-base flex items-center gap-2">
              <Ruler className="h-4 w-4" />
              Dimensiones
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            <div>
              <p className="text-sm text-muted-foreground">Ancho × Alto</p>
              <p className="font-medium text-lg">
                {dimensiones.ancho_mm}mm × {dimensiones.alto_mm}mm
              </p>
            </div>
            <Separator />
            <div className="grid grid-cols-2 gap-4">
              <div>
                <p className="text-sm text-muted-foreground">Área</p>
                <p className="font-semibold">{areaM2} m²</p>
              </div>
              <div>
                <p className="text-sm text-muted-foreground">Perímetro</p>
                <p className="font-semibold">{perimetroMl} ml</p>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Materiales */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base flex items-center gap-2">
            <Package className="h-4 w-4" />
            Materiales
          </CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Material</TableHead>
                <TableHead>Especificación</TableHead>
                <TableHead className="text-right">Precio Unitario</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow>
                <TableCell className="font-medium">Vidrio 1</TableCell>
                <TableCell>{materiales.vidrio_1.descripcion}</TableCell>
                <TableCell className="text-right">
                  {formatCurrency(materiales.vidrio_1.precio)}
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell className="font-medium">Vidrio 2</TableCell>
                <TableCell>{materiales.vidrio_2.descripcion}</TableCell>
                <TableCell className="text-right">
                  {formatCurrency(materiales.vidrio_2.precio)}
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell className="font-medium">Separador</TableCell>
                <TableCell>{materiales.separador.descripcion}</TableCell>
                <TableCell className="text-right">
                  {formatCurrency(materiales.separador.precio)}
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell className="font-medium">Pulido</TableCell>
                <TableCell>{materiales.pulido.descripcion}</TableCell>
                <TableCell className="text-right">
                  {formatCurrency(materiales.pulido.precio)}
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell className="font-medium">Sello Primario</TableCell>
                <TableCell>{materiales.sello_primario.descripcion}</TableCell>
                <TableCell className="text-right">
                  {formatCurrency(materiales.sello_primario.precio)}
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell className="font-medium">Sello Secundario</TableCell>
                <TableCell>{materiales.sello_secundario.descripcion}</TableCell>
                <TableCell className="text-right">
                  {formatCurrency(materiales.sello_secundario.precio)}
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      {/* Resumen de Costos */}
      <CostosSummary costos={resumen_costos} />

      {/* Notas */}
      {notas && (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Notas</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-sm whitespace-pre-wrap">{notas}</p>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
