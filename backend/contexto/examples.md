# 📐 Cómo se Calcula el Precio de un Termopanel (DVH)

## Explicación Simple para el Cliente

Un termopanel (DVH - Doble Vidriado Hermético) está compuesto por **6 materiales diferentes**, y el costo final depende de las **medidas del vidrio** que necesitas.

---

## 🔢 Los Dos Cálculos Básicos

Cuando ingresás las medidas de tu termopanel (ancho × alto en milímetros), el sistema hace automáticamente dos cálculos:

### 1️⃣ **Área (metros cuadrados - m²)**
```
Ejemplo: Termopanel de 1200mm × 800mm
→ 1.2 metros × 0.8 metros = 0.96 m²
```
**Para qué sirve:** Los **vidrios** se cobran por metro cuadrado.

### 2️⃣ **Perímetro (metros lineales - ml)**
```
Ejemplo: Termopanel de 1200mm × 800mm
→ (1.2 + 0.8) × 2 = 4 metros lineales
```
**Para qué sirve:** Todos los materiales que van **alrededor del borde** se cobran por metro lineal.

---

## 🧩 Los 6 Componentes del Costo

Tu termopanel tiene estos 6 componentes, cada uno con su precio:

### **Componentes que se cobran por Área (m²):**

✅ **1. Vidrio Exterior**
   - Ejemplos: Float Incoloro 4mm, Laminado 6mm, etc.
   - **Cálculo:** Precio/m² × 0.96 m²

✅ **2. Vidrio Interior**
   - Ejemplos: Float Incoloro 4mm, Bajo Emisivo, etc.
   - **Cálculo:** Precio/m² × 0.96 m²

---

### **Componentes que se cobran por Perímetro (ml):**

✅ **3. Separador (Cámara de Aire)**
   - La pieza que separa ambos vidrios (12mm, 15mm, etc.)
   - **Cálculo:** Precio/ml × 4 ml

✅ **4. Pulido de Bordes**
   - La terminación de los bordes del vidrio
   - **Cálculo:** Precio/ml × 4 ml

✅ **5. Sello Primario**
   - El sellado interno entre vidrios (butyl, por ejemplo)
   - **Cálculo:** Precio/ml × 4 ml

✅ **6. Sello Secundario**
   - El sellado externo final (hotmel, silicona estructural, etc.)
   - **Cálculo:** Precio/ml × 4 ml

---

## 💰 Ejemplo de Cotización Completa

**Termopanel de 1200mm × 800mm:**

| Componente | Cantidad | Unidad | Precio Unitario | Subtotal |
|------------|----------|--------|-----------------|----------|
| Vidrio 1 - Float Incoloro 4mm | 0.96 | m² | $45.50/m² | **$43.68** |
| Vidrio 2 - Float Incoloro 4mm | 0.96 | m² | $45.50/m² | **$43.68** |
| Separador 12mm Negro | 4.00 | ml | $8.75/ml | **$35.00** |
| Pulido Recto | 4.00 | ml | $12.30/ml | **$49.20** |
| Sello Primario - Butyl | 4.00 | ml | $3.50/ml | **$14.00** |
| Sello Secundario - Hotmel | 4.00 | ml | $5.20/ml | **$20.80** |
| | | | **TOTAL:** | **$206.36** |

---

## 🎯 Ventajas de Este Sistema

✅ **Precisión absoluta:** Usa matemática decimal exacta, sin errores de redondeo
✅ **Transparencia total:** Ves el desglose de cada componente
✅ **Flexibilidad:** Podés elegir materiales de distintas calidades y precios
✅ **Validación automática:** El sistema verifica que las medidas sean fabricables (100-3000mm ancho, 100-2000mm alto)

---

## 📝 Resumen para Recordar

```
COSTO TOTAL =
  (Vidrio 1 × área) +
  (Vidrio 2 × área) +
  (Separador × perímetro) +
  (Pulido × perímetro) +
  (Sello Primario × perímetro) +
  (Sello Secundario × perímetro)
```

Cada componente tiene su precio actualizado en el sistema, y cuando creás una cotización, el cálculo se hace automáticamente en milisegundos.

---

## 📋 Ejemplo de Request API

### Crear una cotización (POST /api/v1/cotizaciones)

```json
{
  "cliente_id": "123e4567-e89b-12d3-a456-426614174000",
  "ancho_mm": 1200,
  "altura_mm": 800,
  "vidrio_1_id": "uuid-vidrio-float-4mm",
  "vidrio_2_id": "uuid-vidrio-float-4mm",
  "separador_id": "uuid-separador-12mm-negro",
  "pulido_id": "uuid-pulido-recto",
  "sello_primario_id": "uuid-butyl",
  "sello_secundario_id": "uuid-hotmel",
  "notas": "Ventana principal del living"
}
```

### Respuesta del sistema

```json
{
  "id": "cotizacion-uuid",
  "numero_cotizacion": "COT-000001",
  "cliente": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "nombre": "Juan Pérez",
    "empresa": "Cristales del Sur SA"
  },
  "dimensiones": {
    "ancho_mm": 1200,
    "altura_mm": 800,
    "area_m2": "0.9600",
    "perimetro_ml": "4.0000"
  },
  "materiales": {
    "vidrio_1": {
      "id": "uuid-vidrio-float-4mm",
      "descripcion": "Float Incoloro 4.0mm",
      "precio": "45.50"
    },
    "vidrio_2": {
      "id": "uuid-vidrio-float-4mm",
      "descripcion": "Float Incoloro 4.0mm",
      "precio": "45.50"
    },
    "separador": {
      "id": "uuid-separador-12mm-negro",
      "descripcion": "Separador 12.0mm Negro",
      "precio": "8.75"
    },
    "pulido": {
      "id": "uuid-pulido-recto",
      "descripcion": "Pulido Recto",
      "precio": "12.30"
    },
    "sello_primario": {
      "id": "uuid-butyl",
      "descripcion": "Sello Primario - Butyl",
      "precio": "3.50"
    },
    "sello_secundario": {
      "id": "uuid-hotmel",
      "descripcion": "Sello Secundario - Hotmel",
      "precio": "5.20"
    }
  },
  "costos": {
    "items": [
      {
        "concepto": "Vidrio 1 - Float Incoloro 4.0mm",
        "cantidad": "0.9600",
        "unidad": "m²",
        "precio": "45.50",
        "total": "43.68"
      },
      {
        "concepto": "Vidrio 2 - Float Incoloro 4.0mm",
        "cantidad": "0.9600",
        "unidad": "m²",
        "precio": "45.50",
        "total": "43.68"
      },
      {
        "concepto": "Separador 12.0mm Negro",
        "cantidad": "4.0000",
        "unidad": "ml",
        "precio": "8.75",
        "total": "35.00"
      },
      {
        "concepto": "Pulido Recto",
        "cantidad": "4.0000",
        "unidad": "ml",
        "precio": "12.30",
        "total": "49.20"
      },
      {
        "concepto": "Sello Primario - Butyl",
        "cantidad": "4.0000",
        "unidad": "ml",
        "precio": "3.50",
        "total": "14.00"
      },
      {
        "concepto": "Sello Secundario - Hotmel",
        "cantidad": "4.0000",
        "unidad": "ml",
        "precio": "5.20",
        "total": "20.80"
      }
    ],
    "total": "206.36"
  },
  "estado": "borrador",
  "notas": "Ventana principal del living",
  "created_at": "2025-10-03T10:30:00Z",
  "updated_at": "2025-10-03T10:30:00Z"
}
```

---

## 🔍 Casos de Uso Comunes

### Caso 1: Termopanel Estándar para Ventana Residencial
- **Dimensiones:** 1000mm × 600mm (área: 0.60 m², perímetro: 3.2 ml)
- **Vidrios:** Float Incoloro 4mm + Float Incoloro 4mm
- **Separador:** 12mm Negro
- **Costo aproximado:** $130 - $150

### Caso 2: Termopanel Premium con Bajo Emisivo
- **Dimensiones:** 1500mm × 1200mm (área: 1.80 m², perímetro: 5.4 ml)
- **Vidrios:** Float Incoloro 6mm + Bajo Emisivo 6mm
- **Separador:** 15mm Plata
- **Costo aproximado:** $350 - $450

### Caso 3: Termopanel Grande para Ventanal
- **Dimensiones:** 2000mm × 1800mm (área: 3.60 m², perímetro: 7.6 ml)
- **Vidrios:** Laminado 8mm + Bajo Emisivo 6mm
- **Separador:** 18mm Negro
- **Costo aproximado:** $700 - $900

---

## ⚠️ Restricciones y Validaciones

El sistema valida automáticamente:

- **Ancho mínimo:** 100mm
- **Ancho máximo:** 3000mm
- **Altura mínima:** 100mm
- **Altura máxima:** 2000mm

Si ingresás medidas fuera de estos rangos, el sistema rechazará la cotización con un error descriptivo.

---

## 📚 Referencias Técnicas

Para más información técnica sobre la implementación:
- **Calculadora DVH:** `backend/pkg/calculator/dvh_calculator.go`
- **Tipo Money:** `backend/pkg/money/money.go`
- **Servicio de Cálculo:** `backend/internal/domain/services/calculadora_costos.go`
- **API Specification:** `backend/contexto/api.md`
