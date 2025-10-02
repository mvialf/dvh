import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { useNavigate } from 'react-router-dom';
import type { ICliente } from '@/types';
import { Button } from '@/components/ui/button';
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { useClientes } from '@/features/clientes/hooks';
import { LoadingSpinner } from '@/components/shared/LoadingSpinner';
import { ErrorMessage } from '@/components/shared/ErrorMessage';
import { Plus } from 'lucide-react';
import { step1ClienteSchema, type Step1ClienteData, type WizardData } from '../../types/schemas';

interface Step1ClienteProps {
  initialData: WizardData;
  onNext: (data: Step1ClienteData) => void;
}

export function Step1Cliente({ initialData, onNext }: Step1ClienteProps) {
  const navigate = useNavigate();
  const { clientes, loading, error, refetch } = useClientes();

  const form = useForm<Step1ClienteData>({
    resolver: zodResolver(step1ClienteSchema),
    defaultValues: {
      cliente_id: initialData.cliente_id || '',
    },
  });

  const onSubmit = (data: Step1ClienteData) => {
    onNext(data);
  };

  if (loading) return <LoadingSpinner />;
  if (error) return <ErrorMessage message={error} onRetry={refetch} />;

  return (
    <div className="space-y-6">
      <div>
        <h3 className="text-lg font-semibold">Seleccionar Cliente</h3>
        <p className="text-sm text-muted-foreground">
          Elige el cliente para esta cotización o crea uno nuevo
        </p>
      </div>

      <Form {...form}>
        <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
          <FormField
            control={form.control}
            name="cliente_id"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Cliente *</FormLabel>
                <Select onValueChange={field.onChange} defaultValue={field.value}>
                  <FormControl>
                    <SelectTrigger>
                      <SelectValue placeholder="Seleccionar cliente..." />
                    </SelectTrigger>
                  </FormControl>
                  <SelectContent>
                    {clientes?.map((cliente: ICliente) => (
                      <SelectItem key={cliente.id} value={cliente.id}>
                        {cliente.nombre} - {cliente.email}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <FormMessage />
              </FormItem>
            )}
          />

          {/* Botón para crear nuevo cliente */}
          <div className="flex items-center gap-2 p-4 bg-muted rounded-lg">
            <p className="text-sm text-muted-foreground flex-1">
              ¿No encuentras el cliente?
            </p>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => navigate('/clientes/nuevo')}
            >
              <Plus className="h-4 w-4 mr-2" />
              Crear Cliente
            </Button>
          </div>

          <div className="flex justify-end pt-4">
            <Button type="submit">
              Siguiente
            </Button>
          </div>
        </form>
      </Form>
    </div>
  );
}
