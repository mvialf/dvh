export const APP_NAME = import.meta.env.VITE_APP_NAME || 'DVHpro';

export const ESTADOS_COTIZACION = [
  { value: 'borrador', label: 'Borrador' },
  { value: 'enviada', label: 'Enviada' },
  { value: 'aprobada', label: 'Aprobada' },
  { value: 'rechazada', label: 'Rechazada' },
] as const;

export const PAGINATION_LIMITS = [10, 25, 50, 100] as const;

export const DEFAULT_PAGE_SIZE = 50;
