import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { toast } from 'sonner';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import { Textarea } from '@/components/ui/textarea';
import { Separator } from '@/components/ui/separator';
import { useCliente } from '@/features/clientes/hooks';
import { usePrecios, useCreateCotizacion } from '../../hooks';
import { LoadingSpinner } from '@/components/shared/LoadingSpinner';
import { step4ResumenSchema, type Step4ResumenData, type CotizacionFormData } from '../../types/schemas';

interface Step4ResumenProps {
  data: CotizacionFormData;
  onBack: () => void;
}

export function Step4Resumen({ data, onBack }: Step4ResumenProps) {
  const navigate = useNavigate();
  const [isSubmitting, setIsSubmitting] = useState(false);

  const { cliente } = useCliente(data.cliente_id);
  const { vidrios, separadores, pulidos, sellos } = usePrecios();
  const { createCotizacion } = useCreateCotizacion();

  const form = useForm<Step4ResumenData>({
    resolver: zodResolver(step4ResumenSchema),
    defaultValues: {
      notas: data.notas || '',
    },
  });

  // Buscar los materiales seleccionados
  const vidrio1 = vidrios.find((v) => v.id === data.vidrio_1_id);
  const vidrio2 = vidrios.find((v) => v.id === data.vidrio_2_id);
  const separador = separadores.find((s) => s.id === data.separador_id);
  const pulido = pulidos.find((p) => p.id === data.pulido_id);
  const selloPrimario = sellos.find((s) => s.id === data.sello_primario_id);
  const selloSecundario = sellos.find((s) => s.id === data.sello_secundario_id);

  // Construir label para separador
  const separadorLabel = separador ? `${separador.espesor_mm}mm ${separador.color}` : '';

  // Calcular área y perímetro
  const areaM2 = ((data.ancho_mm * data.alto_mm) / 1_000_000).toFixed(4);
  const perimetroMl = ((2 * (data.ancho_mm + data.alto_mm)) / 1000).toFixed(3);

  const onSubmit = async (formData: Step4ResumenData) => {
    try {
      setIsSubmitting(true);

      const cotizacionData: CotizacionFormData = {
        ...data,
        notas: formData.notas,
      };

      const newCotizacion = await createCotizacion(cotizacionData);

      toast.success('Cotización creada exitosamente');
      navigate(`/cotizaciones/${newCotizacion.id}`);
    } catch (error) {
      toast.error('Error al crear la cotización');
      console.error('Error creating cotizacion:', error);
    } finally {
      setIsSubmitting(false);
    }
  };

  if (!cliente || !vidrio1 || !vidrio2 || !separador || !pulido || !selloPrimario || !selloSecundario) {
    return <LoadingSpinner />;
  }

  return (
    <div className="space-y-6">
      <div>
        <h3 className="text-lg font-semibold">Resumen de Cotización</h3>
        <p className="text-sm text-muted-foreground">
          Revisa la información antes de crear la cotización
        </p>
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        {/* Cliente */}
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Cliente</CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            <div>
              <p className="text-sm text-muted-foreground">Nombre</p>
              <p className="font-medium">{cliente.nombre}</p>
            </div>
            <div>
              <p className="text-sm text-muted-foreground">Email</p>
              <p className="font-medium">{cliente.email}</p>
            </div>
            {cliente.telefono && (
              <div>
                <p className="text-sm text-muted-foreground">Teléfono</p>
                <p className="font-medium">{cliente.telefono}</p>
              </div>
            )}
          </CardContent>
        </Card>

        {/* Dimensiones */}
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Dimensiones</CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            <div>
              <p className="text-sm text-muted-foreground">Ancho × Alto</p>
              <p className="font-medium">{data.ancho_mm}mm × {data.alto_mm}mm</p>
            </div>
            <div>
              <p className="text-sm text-muted-foreground">Área</p>
              <p className="font-medium">{areaM2} m²</p>
            </div>
            <div>
              <p className="text-sm text-muted-foreground">Perímetro</p>
              <p className="font-medium">{perimetroMl} ml</p>
            </div>
          </CardContent>
        </Card>
      </div>

      {/* Materiales */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Materiales Seleccionados</CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          <div className="grid gap-3 text-sm">
            <div className="flex justify-between">
              <span className="text-muted-foreground">Vidrio 1:</span>
              <span className="font-medium">{vidrio1.tipo_vidrio} {vidrio1.grosor_mm}mm</span>
            </div>
            <Separator />
            <div className="flex justify-between">
              <span className="text-muted-foreground">Vidrio 2:</span>
              <span className="font-medium">{vidrio2.tipo_vidrio} {vidrio2.grosor_mm}mm</span>
            </div>
            <Separator />
            <div className="flex justify-between">
              <span className="text-muted-foreground">Separador:</span>
              <span className="font-medium">{separadorLabel}</span>
            </div>
            <Separator />
            <div className="flex justify-between">
              <span className="text-muted-foreground">Pulido:</span>
              <span className="font-medium">{pulido.tipo_pulido}</span>
            </div>
            <Separator />
            <div className="flex justify-between">
              <span className="text-muted-foreground">Sello Primario:</span>
              <span className="font-medium">{selloPrimario.subtipo} ({selloPrimario.tipo_sello})</span>
            </div>
            <Separator />
            <div className="flex justify-between">
              <span className="text-muted-foreground">Sello Secundario:</span>
              <span className="font-medium">{selloSecundario.subtipo} ({selloSecundario.tipo_sello})</span>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Notas */}
      <Form {...form}>
        <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
          <FormField
            control={form.control}
            name="notas"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Notas (Opcional)</FormLabel>
                <FormControl>
                  <Textarea
                    placeholder="Agregar notas o comentarios adicionales..."
                    className="min-h-[100px]"
                    {...field}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          <div className="flex justify-between pt-4">
            <Button type="button" variant="outline" onClick={onBack} disabled={isSubmitting}>
              Atrás
            </Button>
            <Button type="submit" disabled={isSubmitting}>
              {isSubmitting ? 'Creando...' : 'Crear Cotización'}
            </Button>
          </div>
        </form>
      </Form>
    </div>
  );
}
