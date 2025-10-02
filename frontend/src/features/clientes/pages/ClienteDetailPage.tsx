import { useParams, useNavigate } from 'react-router-dom';
import { ArrowLeft } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { LoadingSpinner } from '@/components/shared/LoadingSpinner';
import { ErrorMessage } from '@/components/shared/ErrorMessage';
import { ClienteCard } from '../components';
import { useCliente } from '../hooks';

/**
 * Página de detalle de un cliente específico
 */
export default function ClienteDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { cliente, loading, error, refetch } = useCliente(id);

  if (error) {
    return (
      <div className="space-y-6">
        <Button variant="ghost" onClick={() => navigate('/clientes')}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          Volver a Clientes
        </Button>
        <ErrorMessage message={error} onRetry={refetch} />
      </div>
    );
  }

  if (loading) {
    return <LoadingSpinner />;
  }

  if (!cliente) {
    return (
      <div className="space-y-6">
        <Button variant="ghost" onClick={() => navigate('/clientes')}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          Volver a Clientes
        </Button>
        <ErrorMessage message="Cliente no encontrado" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <Button variant="ghost" onClick={() => navigate('/clientes')}>
        <ArrowLeft className="mr-2 h-4 w-4" />
        Volver a Clientes
      </Button>

      <ClienteCard cliente={cliente} />
    </div>
  );
}
