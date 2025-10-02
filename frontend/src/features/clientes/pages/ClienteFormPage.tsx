import { useParams, useNavigate } from 'react-router-dom';
import { ArrowLeft } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { LoadingSpinner } from '@/components/shared/LoadingSpinner';
import { ErrorMessage } from '@/components/shared/ErrorMessage';
import { ClienteForm, clienteToFormData } from '../components';
import { useCliente, useCreateCliente, useUpdateCliente } from '../hooks';
import type { ClienteFormData } from '../types/schemas';
import { toast } from 'sonner';

/**
 * Página para crear o editar un cliente
 * Detecta modo según presencia de ID en params
 */
export default function ClienteFormPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const isEditMode = Boolean(id);

  // Hooks para fetch (solo en modo edición)
  const { cliente, loading: loadingCliente, error: errorCliente } = useCliente(id);

  // Hooks para mutations
  const { createCliente, loading: creating } = useCreateCliente();
  const { updateCliente, loading: updating } = useUpdateCliente();

  const loading = creating || updating;

  const handleSubmit = async (data: ClienteFormData) => {
    try {
      if (isEditMode && id) {
        await updateCliente(id, data);
        toast.success('Cliente actualizado exitosamente');
        navigate(`/clientes/${id}`);
      } else {
        const newCliente = await createCliente(data);
        toast.success('Cliente creado exitosamente');
        navigate(`/clientes/${newCliente.id}`);
      }
    } catch (error) {
      toast.error(
        isEditMode
          ? 'Error al actualizar cliente'
          : 'Error al crear cliente'
      );
    }
  };

  // Loading state para modo edición
  if (isEditMode && loadingCliente) {
    return <LoadingSpinner />;
  }

  // Error state para modo edición
  if (isEditMode && errorCliente) {
    return (
      <div className="space-y-6">
        <Button variant="ghost" onClick={() => navigate('/clientes')}>
          <ArrowLeft className="mr-2 h-4 w-4" />
          Volver a Clientes
        </Button>
        <ErrorMessage message={errorCliente} />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <Button variant="ghost" onClick={() => navigate('/clientes')}>
        <ArrowLeft className="mr-2 h-4 w-4" />
        Volver a Clientes
      </Button>

      <Card className="max-w-2xl">
        <CardHeader>
          <CardTitle>
            {isEditMode ? 'Editar Cliente' : 'Nuevo Cliente'}
          </CardTitle>
          <CardDescription>
            {isEditMode
              ? 'Actualiza la información del cliente'
              : 'Completa el formulario para registrar un nuevo cliente'}
          </CardDescription>
        </CardHeader>
        <CardContent>
          <ClienteForm
            defaultValues={cliente ? clienteToFormData(cliente) : undefined}
            onSubmit={handleSubmit}
            loading={loading}
            submitLabel={isEditMode ? 'Actualizar' : 'Crear Cliente'}
          />
        </CardContent>
      </Card>
    </div>
  );
}
