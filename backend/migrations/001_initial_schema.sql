-- Extensiones necesarias
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Tabla de clientes
CREATE TABLE IF NOT EXISTS clientes (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    nombre VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    telefono VARCHAR(50),
    empresa VARCHAR(255),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_clientes_nombre ON clientes(nombre);
CREATE INDEX IF NOT EXISTS idx_clientes_empresa ON clientes(empresa);

-- Tabla de precios de vidrios
CREATE TABLE IF NOT EXISTS precios_vidrios (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tipo_vidrio VARCHAR(100) NOT NULL,
    grosor_mm DECIMAL(5,2) NOT NULL,
    precio_m2 DECIMAL(10,2) NOT NULL,
    activo BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tipo_vidrio, grosor_mm)
);

CREATE INDEX IF NOT EXISTS idx_precios_vidrios_activo ON precios_vidrios(activo);

-- Tabla de precios de separadores
CREATE TABLE IF NOT EXISTS precios_separadores (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    espesor_mm DECIMAL(5,2) NOT NULL,
    color VARCHAR(50) NOT NULL,
    precio_ml DECIMAL(10,2) NOT NULL,
    activo BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(espesor_mm, color)
);

CREATE INDEX IF NOT EXISTS idx_precios_separadores_activo ON precios_separadores(activo);

-- Tabla de precios de pulidos
CREATE TABLE IF NOT EXISTS precios_pulidos (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tipo_pulido VARCHAR(100) NOT NULL,
    precio_ml DECIMAL(10,2) NOT NULL,
    activo BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tipo_pulido)
);

CREATE INDEX IF NOT EXISTS idx_precios_pulidos_activo ON precios_pulidos(activo);

-- Tabla de precios de sellos
CREATE TABLE IF NOT EXISTS precios_sellos (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tipo_sello VARCHAR(50) NOT NULL CHECK (tipo_sello IN ('primario', 'secundario')),
    subtipo VARCHAR(100) NOT NULL,
    precio_ml DECIMAL(10,2) NOT NULL,
    activo BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(tipo_sello, subtipo)
);

CREATE INDEX IF NOT EXISTS idx_precios_sellos_activo ON precios_sellos(activo);

-- Tabla de cotizaciones
CREATE TABLE IF NOT EXISTS cotizaciones (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    numero_cotizacion VARCHAR(50) UNIQUE NOT NULL,
    cliente_id UUID NOT NULL REFERENCES clientes(id),

    -- Dimensiones
    ancho_mm INTEGER NOT NULL CHECK (ancho_mm >= 100 AND ancho_mm <= 3000),
    altura_mm INTEGER NOT NULL CHECK (altura_mm >= 100 AND altura_mm <= 2000),
    area_m2 DECIMAL(10,4) NOT NULL,
    perimetro_ml DECIMAL(10,4) NOT NULL,

    -- Referencias a materiales (guardamos histórico)
    vidrio_1_id UUID NOT NULL REFERENCES precios_vidrios(id),
    vidrio_2_id UUID NOT NULL REFERENCES precios_vidrios(id),
    separador_id UUID NOT NULL REFERENCES precios_separadores(id),
    pulido_id UUID NOT NULL REFERENCES precios_pulidos(id),
    sello_primario_id UUID NOT NULL REFERENCES precios_sellos(id),
    sello_secundario_id UUID NOT NULL REFERENCES precios_sellos(id),

    -- Precios históricos (snapshot al momento de cotizar)
    vidrio_1_precio DECIMAL(10,2) NOT NULL,
    vidrio_2_precio DECIMAL(10,2) NOT NULL,
    separador_precio DECIMAL(10,2) NOT NULL,
    pulido_precio DECIMAL(10,2) NOT NULL,
    sello_primario_precio DECIMAL(10,2) NOT NULL,
    sello_secundario_precio DECIMAL(10,2) NOT NULL,

    -- Costo total
    costo_total DECIMAL(12,2) NOT NULL,

    -- Metadatos
    estado VARCHAR(50) DEFAULT 'borrador' CHECK (estado IN ('borrador', 'enviada', 'aprobada', 'rechazada')),
    notas TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cotizaciones_cliente_id ON cotizaciones(cliente_id);
CREATE INDEX IF NOT EXISTS idx_cotizaciones_estado ON cotizaciones(estado);
CREATE INDEX IF NOT EXISTS idx_cotizaciones_created_at ON cotizaciones(created_at DESC);

-- Trigger para actualizar updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_clientes_updated_at BEFORE UPDATE ON clientes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_cotizaciones_updated_at BEFORE UPDATE ON cotizaciones
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Función para generar número de cotización automático
CREATE SEQUENCE IF NOT EXISTS cotizacion_numero_seq START 1;

CREATE OR REPLACE FUNCTION generate_numero_cotizacion()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.numero_cotizacion IS NULL OR NEW.numero_cotizacion = '' THEN
        NEW.numero_cotizacion := 'COT-' || LPAD(nextval('cotizacion_numero_seq')::TEXT, 6, '0');
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_numero_cotizacion
BEFORE INSERT ON cotizaciones
FOR EACH ROW
EXECUTE FUNCTION generate_numero_cotizacion();
