# 🔧 Instrucciones para Corregir el Error 500

> **⚠️ ESTADO: RESUELTO (2025-10-03)**
> Este problema ha sido corregido en el código. Este archivo se mantiene como referencia histórica.
> Consulta `backend/contexto/implementacion/CHANGELOG.md` sección "Fase 3.1 - Bug Fixes" para detalles.

---

## ✅ Cambios Aplicados Automáticamente

1. **Migration SQL corregida:** Todos los `CREATE INDEX` ahora tienen `IF NOT EXISTS`
2. **Frontend mejorado:** Validación defensiva para evitar crashes con `.map()`
3. **Scripts SQL creados:** Listos para ejecutar en Supabase

---

## 🚨 Pasos Manuales Requeridos

### Paso 1: Ejecutar Scripts SQL en Supabase

**Opción A: Desde Supabase Dashboard (Recomendado para Windows)**

1. Ve a: https://supabase.com/dashboard/project/xigxbdrtznanouomismo/sql/new

2. **Primera Query:** Copia y ejecuta el contenido de `backend/migrations/fix_duplicate_indexes.sql`:
   ```sql
   DROP INDEX IF EXISTS idx_cotizaciones_cliente_id CASCADE;
   DROP INDEX IF EXISTS idx_cotizaciones_estado CASCADE;
   DROP INDEX IF EXISTS idx_cotizaciones_created_at CASCADE;

   SELECT indexname FROM pg_indexes WHERE tablename = 'cotizaciones';
   ```

3. **Segunda Query:** Copia y ejecuta el contenido de `backend/migrations/001_initial_schema.sql` (todo el archivo)

**Opción B: Desde Terminal (si tienes psql instalado)**

```bash
cd backend

# 1. Limpiar índices
psql "postgresql://postgres.xigxbdrtznanouomismo:1Ok0g85aBH1y2QAI@aws-1-sa-east-1.pooler.supabase.com:6543/postgres" -f migrations/fix_duplicate_indexes.sql

# 2. Reaplicar schema
psql "postgresql://postgres.xigxbdrtznanouomismo:1Ok0g85aBH1y2QAI@aws-1-sa-east-1.pooler.supabase.com:6543/postgres" -f migrations/001_initial_schema.sql
```

---

### Paso 2: Reiniciar el Backend

```bash
cd backend
make run
```

**Salida esperada:**
```
{"level":"info","time":"...","message":"Server started on :8080"}
```

---

### Paso 3: Verificar que el Frontend Funciona

1. Abre http://localhost:5173/cotizaciones
2. **NO debería** aparecer el error de `.map is not a function`
3. Si no hay cotizaciones, verás el mensaje "No hay cotizaciones"
4. Si hay error de backend, verás un mensaje de error con botón "Reintentar"

---

## 🔍 Troubleshooting

### Error persiste después de aplicar fix

```bash
# Verificar que los índices se eliminaron correctamente
# En Supabase SQL Editor:
SELECT indexname FROM pg_indexes WHERE tablename = 'cotizaciones';

# Debería mostrar solo: cotizaciones_pkey, cotizaciones_numero_cotizacion_key
```

### Backend no arranca

```bash
# Verificar variables de entorno
cd backend
cat .env | grep DATABASE_URL

# Verificar conexión a base de datos
curl http://localhost:8080/api/v1/precios/vidrios
```

### Frontend muestra error de red

- Asegúrate de que el backend esté corriendo en puerto 8080
- Verifica CORS en el backend
- Revisa la consola del navegador para más detalles

---

## 📝 Resumen de Archivos Modificados

### Backend
- ✅ `backend/migrations/001_initial_schema.sql` - Agregado `IF NOT EXISTS` a todos los índices
- ✅ `backend/migrations/fix_duplicate_indexes.sql` - Script de limpieza (NUEVO)
- ✅ `backend/contexto/troubleshooting/README_FIX.md` - Documentación (MOVIDO)

### Frontend
- ✅ `frontend/src/features/cotizaciones/api/cotizaciones.api.ts` - Manejo correcto de respuesta paginada
- ✅ `frontend/src/features/cotizaciones/hooks/useCotizaciones.ts` - Validación defensiva en hook
- ✅ `frontend/src/features/cotizaciones/components/CotizacionesList.tsx` - Validación antes de `.map()`

---

## ✨ Mejoras Aplicadas

1. **Idempotencia:** Las migraciones ahora se pueden ejecutar múltiples veces sin error
2. **Resiliencia:** El frontend no crashea aunque el backend falle
3. **Debugging:** Scripts SQL documentados para troubleshooting
4. **Manejo de errores:** Mensajes claros al usuario en caso de problemas

---

**¿Todo listo?** Ejecuta los pasos 1-3 y el sistema debería funcionar correctamente. 🚀
