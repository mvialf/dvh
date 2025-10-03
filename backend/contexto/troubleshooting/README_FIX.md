# Fix para Error de Índices Duplicados

> **⚠️ ESTADO: RESUELTO (2025-10-03)**
> Este problema ha sido corregido en las migraciones con `IF NOT EXISTS`.
> Este archivo se mantiene como referencia histórica.
> Consulta `backend/contexto/implementacion/CHANGELOG.md` para detalles.

---

## Problema
El error `index already exists (SQLSTATE 42P05)` ocurre porque los índices ya existen en la base de datos.

## Solución

### Paso 1: Instalar psql (si no lo tienes)

**Windows:**
```bash
# Descargar desde: https://www.postgresql.org/download/windows/
# O usar desde Supabase CLI
npx supabase db push
```

### Paso 2: Ejecutar Scripts en Orden

**Opción A: Desde línea de comandos (recomendado)**
```bash
# 1. Limpiar índices duplicados
psql "$DATABASE_URL" -f migrations/fix_duplicate_indexes.sql

# 2. Reaplicar schema (ahora con IF NOT EXISTS)
psql "$DATABASE_URL" -f migrations/001_initial_schema.sql
```

**Opción B: Desde Supabase Dashboard**
1. Ir a https://supabase.com/dashboard/project/xigxbdrtznanouomismo/sql/new
2. Copiar y ejecutar contenido de `fix_duplicate_indexes.sql`
3. Copiar y ejecutar contenido de `001_initial_schema.sql`

### Paso 3: Verificar

```bash
# El backend debería arrancar sin errores
cd backend
make run
```

## Variables de Entorno

Asegúrate de tener en `backend/.env`:
```
DATABASE_URL=postgresql://postgres.xigxbdrtznanouomismo:1Ok0g85aBH1y2QAI@aws-1-sa-east-1.pooler.supabase.com:6543/postgres
```
