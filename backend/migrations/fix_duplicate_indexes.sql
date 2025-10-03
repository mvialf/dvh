-- Script para limpiar índices duplicados
-- Ejecutar ANTES de reaplicar 001_initial_schema.sql

-- Eliminar todos los índices de cotizaciones para recrearlos limpios
DROP INDEX IF EXISTS idx_cotizaciones_cliente_id CASCADE;
DROP INDEX IF EXISTS idx_cotizaciones_estado CASCADE;
DROP INDEX IF EXISTS idx_cotizaciones_created_at CASCADE;

-- Verificar que se eliminaron
SELECT indexname FROM pg_indexes WHERE tablename = 'cotizaciones';
