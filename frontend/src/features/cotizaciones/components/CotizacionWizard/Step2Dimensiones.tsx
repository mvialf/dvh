import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Button } from '@/components/ui/button';
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
  FormDescription,
} from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import { Card, CardContent } from '@/components/ui/card';
import { step2DimensionesSchema, type Step2DimensionesData, type WizardData } from '../../types/schemas';

interface Step2DimensionesProps {
  initialData: WizardData;
  onNext: (data: Step2DimensionesData) => void;
  onBack: () => void;
}

export function Step2Dimensiones({ initialData, onNext, onBack }: Step2DimensionesProps) {
  const form = useForm<Step2DimensionesData>({
    resolver: zodResolver(step2DimensionesSchema),
    defaultValues: {
      ancho_mm: initialData.ancho_mm || 0,
      alto_mm: initialData.alto_mm || 0,
    },
  });

  const anchoValue = form.watch('ancho_mm');
  const altoValue = form.watch('alto_mm');

  // Calcular área en m² (ancho * alto / 1,000,000)
  const areaM2 = (anchoValue && altoValue)
    ? ((anchoValue * altoValue) / 1_000_000).toFixed(4)
    : '0.0000';

  // Calcular perímetro en ml (2 * (ancho + alto) / 1000)
  const perimetroMl = (anchoValue && altoValue)
    ? ((2 * (anchoValue + altoValue)) / 1000).toFixed(3)
    : '0.000';

  const onSubmit = (data: Step2DimensionesData) => {
    onNext(data);
  };

  // Calcular escala para preview visual (max 300px)
  const maxDimension = Math.max(anchoValue || 1, altoValue || 1);
  const scale = 300 / maxDimension;
  const previewWidth = (anchoValue || 0) * scale;
  const previewHeight = (altoValue || 0) * scale;

  return (
    <div className="space-y-6">
      <div>
        <h3 className="text-lg font-semibold">Dimensiones del DVH</h3>
        <p className="text-sm text-muted-foreground">
          Especifica las medidas en milímetros
        </p>
      </div>

      <Form {...form}>
        <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
          <div className="grid grid-cols-2 gap-4">
            <FormField
              control={form.control}
              name="ancho_mm"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Ancho (mm) *</FormLabel>
                  <FormControl>
                    <Input
                      type="number"
                      placeholder="1200"
                      {...field}
                      onChange={(e) => field.onChange(Number(e.target.value))}
                    />
                  </FormControl>
                  <FormDescription>
                    Mínimo: 200mm, Máximo: 3000mm
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="alto_mm"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Alto (mm) *</FormLabel>
                  <FormControl>
                    <Input
                      type="number"
                      placeholder="800"
                      {...field}
                      onChange={(e) => field.onChange(Number(e.target.value))}
                    />
                  </FormControl>
                  <FormDescription>
                    Mínimo: 200mm, Máximo: 3000mm
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />
          </div>

          {/* Preview y Cálculos */}
          {anchoValue > 0 && altoValue > 0 && (
            <Card>
              <CardContent className="pt-6">
                <div className="grid grid-cols-2 gap-6">
                  {/* Preview Visual */}
                  <div>
                    <h4 className="text-sm font-semibold mb-3">Vista Previa</h4>
                    <div className="flex items-center justify-center h-[300px] bg-muted rounded-lg">
                      <div
                        className="border-4 border-primary bg-primary/10 rounded"
                        style={{
                          width: `${previewWidth}px`,
                          height: `${previewHeight}px`,
                        }}
                      />
                    </div>
                    <p className="text-xs text-center text-muted-foreground mt-2">
                      {anchoValue}mm × {altoValue}mm
                    </p>
                  </div>

                  {/* Cálculos */}
                  <div>
                    <h4 className="text-sm font-semibold mb-3">Cálculos</h4>
                    <div className="space-y-4">
                      <div className="p-4 bg-muted rounded-lg">
                        <p className="text-sm text-muted-foreground">Área</p>
                        <p className="text-2xl font-bold">{areaM2} m²</p>
                      </div>
                      <div className="p-4 bg-muted rounded-lg">
                        <p className="text-sm text-muted-foreground">Perímetro</p>
                        <p className="text-2xl font-bold">{perimetroMl} ml</p>
                      </div>
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          )}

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
