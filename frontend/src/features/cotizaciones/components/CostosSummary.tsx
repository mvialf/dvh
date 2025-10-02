import type { IResumenCostos } from '@/types';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { formatCurrency } from '@/lib/utils/format';

interface CostosSummaryProps {
  costos: IResumenCostos;
  className?: string;
}

export function CostosSummary({ costos, className }: CostosSummaryProps) {
  return (
    <Card className={className}>
      <CardHeader>
        <CardTitle className="text-lg">Resumen de Costos</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        {/* Items de costos */}
        <div className="space-y-2">
          {costos.items.map((item, index) => (
            <div key={index} className="flex justify-between text-sm">
              <span className="text-muted-foreground">
                {item.concepto} ({item.cantidad} {item.unidad}):
              </span>
              <span className="font-medium">{formatCurrency(item.total)}</span>
            </div>
          ))}
        </div>

        <Separator />

        {/* Subtotal */}
        <div className="flex justify-between text-sm">
          <span className="text-muted-foreground">Subtotal:</span>
          <span className="font-semibold">{formatCurrency(costos.subtotal)}</span>
        </div>

        <Separator />

        {/* Total final */}
        <div className="flex justify-between">
          <span className="font-semibold">Total:</span>
          <span className="text-xl font-bold text-primary">
            {formatCurrency(costos.total)}
          </span>
        </div>
      </CardContent>
    </Card>
  );
}
