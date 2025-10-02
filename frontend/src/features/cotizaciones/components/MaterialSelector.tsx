import type {
  IPrecioVidrio,
  IPrecioSeparador,
  IPrecioPulido,
  IPrecioSello,
} from '@/types';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { formatCurrency } from '@/lib/utils/format';

type Material = IPrecioVidrio | IPrecioSeparador | IPrecioPulido | IPrecioSello;

interface MaterialSelectorProps {
  label: string;
  placeholder?: string;
  materiales: Material[];
  value: string;
  onChange: (value: string) => void;
  disabled?: boolean;
  error?: string;
}

function getMaterialLabel(material: Material): string {
  if ('tipo_vidrio' in material) {
    // Es un vidrio
    return `${material.tipo_vidrio} ${material.grosor_mm}mm - ${formatCurrency(material.precio_m2)}/m²`;
  }
  if ('espesor_mm' in material) {
    // Es un separador
    return `${material.espesor_mm}mm ${material.color} - ${formatCurrency(material.precio_ml)}/ml`;
  }
  if ('tipo_pulido' in material) {
    // Es un pulido
    return `${material.tipo_pulido} - ${formatCurrency(material.precio_ml)}/ml`;
  }
  // Es un sello
  return `${material.subtipo} (${material.tipo_sello}) - ${formatCurrency(material.precio_ml)}/ml`;
}

export function MaterialSelector({
  label,
  placeholder = 'Seleccionar...',
  materiales,
  value,
  onChange,
  disabled = false,
  error,
}: MaterialSelectorProps) {
  return (
    <div className="space-y-2">
      <label className="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70">
        {label}
      </label>
      <Select value={value} onValueChange={onChange} disabled={disabled}>
        <SelectTrigger className={error ? 'border-destructive' : ''}>
          <SelectValue placeholder={placeholder} />
        </SelectTrigger>
        <SelectContent>
          {materiales.map((material) => (
            <SelectItem key={material.id} value={material.id}>
              {getMaterialLabel(material)}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {error && (
        <p className="text-sm text-destructive">{error}</p>
      )}
    </div>
  );
}
