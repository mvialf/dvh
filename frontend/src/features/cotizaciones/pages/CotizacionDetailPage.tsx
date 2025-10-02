import { useParams, useNavigate } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import { LoadingSpinner } from '@/components/shared/LoadingSpinner';
import { ErrorMessage } from '@/components/shared/ErrorMessage';
import { CotizacionDetail } from '../components';
import { useCotizacion } from '../hooks';
import { ArrowLeft } from 'lucide-react';

export default function CotizacionDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { data: cotizacion, loading, error, refetch } = useCotizacion(id);

  if (loading) return <LoadingSpinner />;
  if (error) return <ErrorMessage message={error} onRetry={refetch} />;
  if (!cotizacion) return <ErrorMessage message="Cotización no encontrada" />;

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <Button
          variant="ghost"
          size="sm"
          onClick={() => navigate('/cotizaciones')}
          className="mb-4"
        >
          <ArrowLeft className="h-4 w-4 mr-2" />
          Volver a Cotizaciones
        </Button>
      </div>

      {/* Detalle */}
      <CotizacionDetail cotizacion={cotizacion} />
    </div>
  );
}
