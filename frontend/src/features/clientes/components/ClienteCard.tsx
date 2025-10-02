import { useNavigate } from 'react-router-dom';
import { Mail, Phone, Building, Calendar, Edit } from 'lucide-react';
import { Button } from '@/components/ui/button';
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import type { ICliente } from '@/types';
import { formatDate } from '@/lib/utils/format';

interface ClienteCardProps {
  cliente: ICliente;
}

/**
 * Card que muestra la información detallada de un cliente
 */
export function ClienteCard({ cliente }: ClienteCardProps) {
  const navigate = useNavigate();

  return (
    <Card>
      <CardHeader>
        <div className="flex items-start justify-between">
          <div>
            <CardTitle className="text-2xl">{cliente.nombre}</CardTitle>
            <CardDescription>Cliente desde {formatDate(cliente.created_at)}</CardDescription>
          </div>
          <Button
            variant="outline"
            size="sm"
            onClick={() => navigate(`/clientes/${cliente.id}/editar`)}
          >
            <Edit className="mr-2 h-4 w-4" />
            Editar
          </Button>
        </div>
      </CardHeader>

      <CardContent className="space-y-4">
        {/* Email */}
        <div className="flex items-center gap-3">
          <Mail className="h-5 w-5 text-muted-foreground" />
          <div>
            <p className="text-sm font-medium">Email</p>
            <a
              href={`mailto:${cliente.email}`}
              className="text-sm text-primary hover:underline"
            >
              {cliente.email}
            </a>
          </div>
        </div>

        {/* Teléfono */}
        {cliente.telefono && (
          <div className="flex items-center gap-3">
            <Phone className="h-5 w-5 text-muted-foreground" />
            <div>
              <p className="text-sm font-medium">Teléfono</p>
              <a
                href={`tel:${cliente.telefono}`}
                className="text-sm text-primary hover:underline"
              >
                {cliente.telefono}
              </a>
            </div>
          </div>
        )}

        {/* Empresa */}
        {cliente.empresa && (
          <div className="flex items-center gap-3">
            <Building className="h-5 w-5 text-muted-foreground" />
            <div>
              <p className="text-sm font-medium">Empresa</p>
              <p className="text-sm text-muted-foreground">{cliente.empresa}</p>
            </div>
          </div>
        )}

        <Separator />

        {/* Metadata */}
        <div className="flex items-center gap-3 text-sm text-muted-foreground">
          <Calendar className="h-4 w-4" />
          <span>Última actualización: {formatDate(cliente.updated_at)}</span>
        </div>
      </CardContent>
    </Card>
  );
}
