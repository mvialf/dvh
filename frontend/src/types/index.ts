// Cliente
export interface ICliente {
  id: string;
  nombre: string;
  email: string;
  telefono: string;
  empresa: string;
  created_at: string;
  updated_at: string;
}

// Cotización
export interface ICotizacion {
  id: string;
  numero_cotizacion: string;
  cliente_id: string;
  cliente?: ICliente;
  dimensiones: IDimensiones;
  materiales: IMateriales;
  resumen_costos: IResumenCostos;
  estado: 'borrador' | 'enviada' | 'aprobada' | 'rechazada';
  notas: string;
  created_at: string;
  updated_at: string;
}

export interface IDimensiones {
  ancho_mm: number;
  alto_mm: number;
  area_m2: string;
  perimetro_ml: string;
}

export interface IMateriales {
  vidrio_1: IMaterialSeleccionado;
  vidrio_2: IMaterialSeleccionado;
  separador: IMaterialSeleccionado;
  pulido: IMaterialSeleccionado;
  sello_primario: IMaterialSeleccionado;
  sello_secundario: IMaterialSeleccionado;
}

export interface IMaterialSeleccionado {
  id: string;
  descripcion: string;
  precio: string;
}

export interface IResumenCostos {
  items: ICostoItem[];
  subtotal: string;
  total: string;
}

export interface ICostoItem {
  concepto: string;
  cantidad: string;
  unidad: string;
  precio: string;
  total: string;
}

// Precios
export interface IPrecioVidrio {
  id: string;
  tipo_vidrio: string;
  grosor_mm: string;
  precio_m2: string;
  activo: boolean;
}

export interface IPrecioSeparador {
  id: string;
  espesor_mm: string;
  color: string;
  precio_ml: string;
  activo: boolean;
}

export interface IPrecioPulido {
  id: string;
  tipo_pulido: string;
  precio_ml: string;
  activo: boolean;
}

export interface IPrecioSello {
  id: string;
  tipo_sello: 'primario' | 'secundario';
  subtipo: string;
  precio_ml: string;
  activo: boolean;
}

// API Response
export interface IApiError {
  codigo: string;
  mensaje: string;
  detalles?: unknown;
}
