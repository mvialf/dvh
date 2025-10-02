-- Seed de precios de vidrios
INSERT INTO precios_vidrios (tipo_vidrio, grosor_mm, precio_m2, activo) VALUES
('Float Incoloro', 4.0, 45.50, TRUE),
('Float Incoloro', 6.0, 58.30, TRUE),
('Float Incoloro', 8.0, 72.10, TRUE),
('Float Bronce', 4.0, 52.20, TRUE),
('Float Bronce', 6.0, 65.80, TRUE),
('Float Gris', 4.0, 52.20, TRUE),
('Float Gris', 6.0, 65.80, TRUE),
('Laminado 3+3', 6.0, 95.00, TRUE),
('Laminado 4+4', 8.0, 120.50, TRUE);

-- Seed de precios de separadores
INSERT INTO precios_separadores (espesor_mm, color, precio_ml, activo) VALUES
(9.0, 'Negro', 7.50, TRUE),
(12.0, 'Negro', 8.75, TRUE),
(15.0, 'Negro', 10.20, TRUE),
(9.0, 'Plateado', 8.00, TRUE),
(12.0, 'Plateado', 9.30, TRUE),
(15.0, 'Plateado', 10.80, TRUE);

-- Seed de precios de pulidos
INSERT INTO precios_pulidos (tipo_pulido, precio_ml, activo) VALUES
('Pulido Recto', 12.30, TRUE),
('Pulido Bisel', 15.80, TRUE),
('Sin Pulido', 0.00, TRUE);

-- Seed de precios de sellos
INSERT INTO precios_sellos (tipo_sello, subtipo, precio_ml, activo) VALUES
('primario', 'Butilo', 4.50, TRUE),
('secundario', 'Polisulfuro', 5.20, TRUE),
('secundario', 'Silicona', 5.80, TRUE),
('secundario', 'Hotmelt', 4.90, TRUE);

-- Cliente de prueba
INSERT INTO clientes (nombre, email, telefono, empresa) VALUES
('Juan Pérez', 'juan.perez@example.com', '+54 11 1234-5678', 'Cristales del Sur SA');
