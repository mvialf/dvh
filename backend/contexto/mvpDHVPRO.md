DVH Backend MVP - Product Requirements Document

1. Visión del Producto
   Objetivo
   Desarrollar un backend API REST para empresas fabricantes y comercializadoras de cristales y DVH (Doble Vidriado Hermético) que permita:

Gestionar catálogos de precios de materiales
Crear cotizaciones automáticas basadas en dimensiones y especificaciones
Mantener histórico de cotizaciones y clientes
Alcance MVP
Sistema backend funcional que permita operaciones CRUD básicas y cálculo de cotizaciones.

2. Requisitos Funcionales
   RF001 - Gestión de Precios
   Como administrador del sistema
   Quiero gestionar los precios de materiales (vidrios, separadores, pulidos, sellos)
   Para mantener actualizado el catálogo de costos

Criterios de Aceptación:

Listar precios activos por categoría
Crear/actualizar precios
Desactivar precios (soft delete)
Validar unicidad por tipo/especificación
RF002 - Gestión de Clientes
Como usuario del sistema
Quiero gestionar información de clientes
Para asociar cotizaciones a clientes específicos

Criterios de Aceptación:

Crear cliente con datos básicos (nombre, email, teléfono, empresa)
Validar formato de email
Buscar clientes por nombre/empresa
RF003 - Creación de Cotizaciones
Como usuario del sistema
Quiero crear cotizaciones especificando dimensiones y materiales
Para obtener el costo total automáticamente

Criterios de Aceptación:

Especificar dimensiones (ancho/alto en mm)
Seleccionar materiales de catálogos activos
Calcular automáticamente:
Área en m²
Perímetro en ml
Costos por material
Costo total
Generar número de cotización automático
Mantener precios históricos
RF004 - Consulta de Cotizaciones
Como usuario del sistema
Quiero consultar cotizaciones creadas
Para revisar detalles y costos

Criterios de Aceptación:

Obtener cotización por ID
Listar cotizaciones por cliente
Incluir detalles de materiales seleccionados
Mostrar resumen de costos desglosado 3. Requisitos Técnicos
Stack Tecnológico
Backend: Go 1.22+
Base de Datos: Supabase PostgreSQL
Router: Chi Router
ORM: sqlx
Autenticación: Supabase Auth (preparado, no implementado en MVP)
Arquitectura
Arquitectura hexagonal (ports & adapters)
Separación clara entre dominio, servicios y adapters
Tipo Money personalizado para manejo preciso de decimales
Performance
Respuesta de APIs < 500ms
Soporte para 100 usuarios concurrentes
Índices en queries principales 4. API Endpoints MVP
Precios
GET /api/v1/precios/vidrios - Listar precios de vidrios activos
GET /api/v1/precios/separadores - Listar precios de separadores activos  
GET /api/v1/precios/pulidos - Listar precios de pulidos activos
GET /api/v1/precios/sellos - Listar precios de sellos activos
Clientes
POST /api/v1/clientes - Crear cliente
GET /api/v1/clientes/:id - Obtener cliente por ID
GET /api/v1/clientes - Listar clientes (con filtro opcional)
Cotizaciones
POST /api/v1/cotizaciones - Crear cotización
GET /api/v1/cotizaciones/:id - Obtener cotización por ID
GET /api/v1/cotizaciones - Listar cotizaciones (con filtros opcionales)
Health Check
GET /health - Health check del servicio 5. Estructura de Datos
Request: Crear Cotización
json
{
"cliente_id": "uuid",
"ancho_mm": 1200,
"altura_mm": 800,
"vidrio_1_id": "uuid",
"vidrio_2_id": "uuid",
"separador_id": "uuid",
"pulido_id": "uuid",
"sello_primario_id": "uuid",
"sello_secundario_id": "uuid",
"notas": "string opcional"
}
Response: Cotización Completa
json
{
"id": "uuid",
"numero_cotizacion": "COT-000001",
"cliente": {
"id": "uuid",
"nombre": "Cliente Ejemplo",
"empresa": "Empresa SA"
},
"dimensiones": {
"ancho_mm": 1200,
"altura_mm": 800,
"area_m2": "0.9600",
"perimetro_ml": "4.000"
},
"materiales": {
"vidrio_1": {
"tipo": "Float Incoloro",
"grosor_mm": "4.0",
"precio_m2": "45.50"
},
"vidrio_2": {
"tipo": "Float Incoloro",
"grosor_mm": "4.0",
"precio_m2": "45.50"
}
// ... otros materiales
},
"costos": {
"items": [
{
"concepto": "Vidrio 1 - Float Incoloro 4mm",
"cantidad": "0.9600",
"unidad": "m²",
"precio": "45.50",
"total": "43.68"
}
// ... otros items
],
"total": "156.78"
},
"estado": "borrador",
"created_at": "2025-09-16T10:30:00Z"
} 6. Validaciones
Cotizaciones
Dimensiones mínimas: 100mm x 100mm
Dimensiones máximas: 3000mm x 2000mm
Todos los materiales deben estar activos
Cliente debe existir
Precios
Precios > 0
Grosor/espesor > 0
Tipos de materiales de catálogo predefinido 7. Fases de Implementación
Fase 1: Fundación (2-3 días)
Setup inicial del proyecto
Configuración y conexión a Supabase
Modelos de dominio
Migraciones de base de datos
Calculadora completa
Servidor HTTP básico
Fase 2: Core MVP (3-4 días)
Repository pattern para cotizaciones
Services de cotizaciones
Endpoints básicos de cotizaciones
Endpoints de consulta de precios
Testing básico
Fase 3: Completar MVP (2-3 días)
CRUD completo de clientes
Validaciones robustas
Manejo de errores
Logging
Documentación API 8. Definición de Hecho (MVP)
El MVP estará completo cuando:

✅ Servidor arranca y se conecta a Supabase
✅ Se puede crear una cotización vía API
✅ Se puede consultar cotización con todos los detalles
✅ Se pueden listar precios activos
✅ Cálculos de costos son precisos
✅ Validaciones básicas funcionan
✅ Manejo de errores devuelve responses consistentes
✅ Health check responde correctamente 9. Fuera del Alcance MVP
Autenticación/autorización (preparado pero no implementado)
Upload de archivos
Reportes/exportación
Notificaciones
Audit log
Cache
Rate limiting
Gestión de estados de cotización (aprobada, rechazada, etc.)
CRUD completo de precios (solo lectura en MVP)
