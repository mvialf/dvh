import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button } from '@/components/ui/button';
import { Form } from '@/components/ui/form';
import { LoadingSpinner } from '@/components/shared/LoadingSpinner';
import { ErrorMessage } from '@/components/shared/ErrorMessage';
import { MaterialSelector } from '../MaterialSelector';
import { usePrecios } from '../../hooks';
import { step3MaterialesSchema, type Step3MaterialesData, type WizardData } from '../../types/schemas';

interface Step3MaterialesProps {
  initialData: WizardData;
  onNext: (data: Step3MaterialesData) => void;
  onBack: () => void;
}

export function Step3Materiales({ initialData, onNext, onBack }: Step3MaterialesProps) {
  const { vidrios, separadores, pulidos, sellos, loading, error, refetch } = usePrecios();

  const form = useForm<Step3MaterialesData>({
    resolver: zodResolver(step3MaterialesSchema),
    defaultValues: {
      vidrio_1_id: initialData.vidrio_1_id || '',
      vidrio_2_id: initialData.vidrio_2_id || '',
      separador_id: initialData.separador_id || '',
      pulido_id: initialData.pulido_id || '',
      sello_primario_id: initialData.sello_primario_id || '',
      sello_secundario_id: initialData.sello_secundario_id || '',
    },
  });

  const onSubmit = (data: Step3MaterialesData) => {
    onNext(data);
  };

  if (loading) return <LoadingSpinner />;
  if (error) return <ErrorMessage message={error} onRetry={refetch} />;

  return (
    <div className="space-y-6">
      <div>
        <h3 className="text-lg font-semibold">Selección de Materiales</h3>
        <p className="text-sm text-muted-foreground">
          Elige los vidrios y accesorios para el DVH
        </p>
      </div>

      <Form {...form}>
        <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
          {/* Vidrios */}
          <div className="space-y-4">
            <h4 className="font-medium">Vidrios</h4>
            <div className="grid grid-cols-2 gap-4">
              <MaterialSelector
                label="Vidrio 1 *"
                placeholder="Seleccionar vidrio 1..."
                materiales={vidrios}
                value={form.watch('vidrio_1_id')}
                onChange={(value) => form.setValue('vidrio_1_id', value)}
                error={form.formState.errors.vidrio_1_id?.message}
              />
              <MaterialSelector
                label="Vidrio 2 *"
                placeholder="Seleccionar vidrio 2..."
                materiales={vidrios}
                value={form.watch('vidrio_2_id')}
                onChange={(value) => form.setValue('vidrio_2_id', value)}
                error={form.formState.errors.vidrio_2_id?.message}
              />
            </div>
          </div>

          {/* Separador */}
          <div className="space-y-4">
            <h4 className="font-medium">Separador</h4>
            <MaterialSelector
              label="Separador *"
              placeholder="Seleccionar separador..."
              materiales={separadores}
              value={form.watch('separador_id')}
              onChange={(value) => form.setValue('separador_id', value)}
              error={form.formState.errors.separador_id?.message}
            />
          </div>

          {/* Pulido */}
          <div className="space-y-4">
            <h4 className="font-medium">Pulido</h4>
            <MaterialSelector
              label="Tipo de Pulido *"
              placeholder="Seleccionar pulido..."
              materiales={pulidos}
              value={form.watch('pulido_id')}
              onChange={(value) => form.setValue('pulido_id', value)}
              error={form.formState.errors.pulido_id?.message}
            />
          </div>

          {/* Sellos */}
          <div className="space-y-4">
            <h4 className="font-medium">Sellos</h4>
            <div className="grid grid-cols-2 gap-4">
              <MaterialSelector
                label="Sello Primario *"
                placeholder="Seleccionar sello primario..."
                materiales={sellos}
                value={form.watch('sello_primario_id')}
                onChange={(value) => form.setValue('sello_primario_id', value)}
                error={form.formState.errors.sello_primario_id?.message}
              />
              <MaterialSelector
                label="Sello Secundario *"
                placeholder="Seleccionar sello secundario..."
                materiales={sellos}
                value={form.watch('sello_secundario_id')}
                onChange={(value) => form.setValue('sello_secundario_id', value)}
                error={form.formState.errors.sello_secundario_id?.message}
              />
            </div>
          </div>

          <div className="flex justify-between pt-4">
            <Button type="button" variant="outline" onClick={onBack}>
              Atrás
            </Button>
            <Button type="submit">
              Siguiente
            </Button>
          </div>
        </form>
      </Form>
    </div>
  );
}
