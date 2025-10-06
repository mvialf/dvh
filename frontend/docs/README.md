# =Ú Documentación Frontend - DVHpro

> **Bienvenido a la documentación completa del frontend de DVHpro**
>
> Esta carpeta contiene toda la documentación técnica del proyecto frontend: arquitectura, patrones, convenciones, integraciones y especificaciones de API.

---

## <¯ Objetivo de esta Documentación

Proporcionar un recurso completo y actualizado para desarrolladores que trabajan en el frontend de DVHpro, cubriendo desde la configuración inicial hasta patrones avanzados y especificaciones de integración con el backend.

---

## =Ö Documentos del Plan

### **[00 - Plan de Implementación](./00-plan-implementacion.md)**

Visión general del plan de desarrollo del frontend en fases.

**Contenido:**
- Roadmap completo (Fases 1-6)
- Hitos y entregables
- Criterios de éxito por fase
- Estado actual: MVP completado (Fase 3)

**ñ Tiempo de lectura:** 12 minutos
**=e Audiencia:** PM, Arquitectos, Desarrolladores

---

### **[01 - Setup Inicial](./01-setup-inicial.md)**

Guía paso a paso para configurar el entorno de desarrollo.

**Contenido:**
- Instalación de dependencias
- Configuración del proyecto (Vite, TypeScript, Tailwind)
- Setup de shadcn/ui
- Variables de entorno
- Scripts de npm

**ñ Tiempo de lectura:** 15 minutos
**=e Audiencia:** Nuevos desarrolladores

---

### **[02 - Arquitectura](./02-arquitectura.md)**

Arquitectura feature-based del frontend y organización de código.

**Contenido:**
- Arquitectura feature-based
- Estructura de carpetas
- Flujo de datos (Component ’ Store ’ API ’ Backend)
- Principios SOLID aplicados al frontend
- Separación de responsabilidades

**ñ Tiempo de lectura:** 18 minutos
**=e Audiencia:** Desarrolladores, Arquitectos

---

### **[03 - Features y Componentes](./03-features-y-componentes.md)**

Guía de los módulos (features) implementados y componentes compartidos.

**Contenido:**
- Módulo Clientes (CRUD)
- Módulo Cotizaciones
- Componentes compartidos (Layout, Sidebar, Header)
- Componentes shadcn/ui disponibles
- Patrones de composición

**ñ Tiempo de lectura:** 20 minutos
**=e Audiencia:** Desarrolladores

---

### **[04 - Patrones de Código](./04-patrones-codigo.md)** ( NUEVO

Patrones y mejores prácticas del stack tecnológico.

**Contenido:**
- **shadcn/ui:** Cómo agregar y customizar componentes
- **Tailwind CSS:** Utility-first, helper `cn()`, dark mode
- **Zustand:** Manejo de estado global por feature
- **Axios:** API calls, manejo de errores, interceptors
- **react-hook-form + Zod:** Formularios con validación
- **React Router v7:** Navegación y rutas
- **next-themes:** Dark/light mode
- **Sonner:** Toast notifications

**ñ Tiempo de lectura:** 15 minutos
**=e Audiencia:** Desarrolladores

---

### **[05 - Convenciones de Código](./05-convenciones.md)** ( NUEVO

Estándares y convenciones del proyecto.

**Contenido:**
- **TypeScript:** Tipos, interfaces, DTOs
- **Path Aliases:** Uso de `@/` imports
- **Variables de Entorno:** Configuración con Vite
- **Nombrado:** PascalCase, camelCase, kebab-case
- **Organización de Imports:** Orden y agrupación
- **Performance:** Lazy loading, memoización, `useMemo`, `useCallback`
- **ESLint:** Reglas y configuración

**ñ Tiempo de lectura:** 10 minutos
**=e Audiencia:** Todos los desarrolladores

---

### **[06 - Roadmap](./06-roadmap.md)**

Plan futuro post-MVP y features planeadas.

**Contenido:**
- Fase 4: Autenticación (Supabase Auth)
- Fase 5: Features avanzadas (PDF export, email, WhatsApp)
- Fase 6: Optimizaciones (cache, lazy loading, tests E2E)

**ñ Tiempo de lectura:** 8 minutos
**=e Audiencia:** PM, Líderes técnicos

---

### **[07 - Integración con Backend](./07-integracion-backend.md)** ( NUEVO

Guía completa de integración con la API Go del backend.

**Contenido:**
- Información del backend (Go, Chi, Supabase, Arquitectura Hexagonal)
- Base URL y configuración de Axios
- Formato de respuestas (success/error)
- Manejo de errores (códigos, helpers)
- Autenticación (próximamente)
- Ejemplos completos de integración

**ñ Tiempo de lectura:** 12 minutos
**=e Audiencia:** Desarrolladores

---

## = Especificaciones de API

Documentación detallada de cada endpoint del backend.

### **[API - Clientes](./api/clientes.md)** ( NUEVO

**Endpoints:**
- `GET /clientes` - Listar con búsqueda y paginación
- `GET /clientes/:id` - Obtener por ID
- `POST /clientes` - Crear nuevo
- `PUT /clientes/:id` - Actualizar

**Incluye:**
- Tipos TypeScript completos
- Módulo API (`clientes.api.ts`)
- Ejemplos de uso con react-hook-form + Zod
- Manejo de errores específicos

**ñ Tiempo de lectura:** 10 minutos

---

### **[API - Cotizaciones](./api/cotizaciones.md)** ( NUEVO

**Endpoints:**
- `GET /cotizaciones` - Listar con filtros
- `GET /cotizaciones/:id` - Detalle completo
- `POST /cotizaciones` - Crear con cálculo automático

**Incluye:**
- Tipos TypeScript (Cotizacion, Material, Costos)
- Validaciones de dimensiones y materiales
- Ejemplos de formularios
- Desglose de costos

**ñ Tiempo de lectura:** 12 minutos

---

### **[API - Precios](./api/precios.md)** ( NUEVO

**Endpoints (solo GET):**
- `GET /precios/vidrios` - Vidrios activos
- `GET /precios/separadores` - Separadores activos
- `GET /precios/pulidos` - Pulidos activos
- `GET /precios/sellos` - Sellos activos

**Incluye:**
- Tipos TypeScript por categoría
- Store de Zustand para precios
- Carga paralela con `Promise.all`
- Uso en formularios de cotización

**ñ Tiempo de lectura:** 8 minutos

---

## >í Orden de Lectura Recomendado

### Para **Nuevos Desarrolladores** (First Day Setup)

1. [01 - Setup Inicial](./01-setup-inicial.md) - Configurar entorno
2. [02 - Arquitectura](./02-arquitectura.md) - Entender estructura
3. [05 - Convenciones](./05-convenciones.md) - Aprender estándares
4. [04 - Patrones de Código](./04-patrones-codigo.md) - Dominar el stack
5. [03 - Features y Componentes](./03-features-y-componentes.md) - Explorar features

**Tiempo total:** ~1.5 horas

---

### Para **Desarrolladores Experimentados** (Quick Onboarding)

1. [02 - Arquitectura](./02-arquitectura.md) - Visión general
2. [04 - Patrones de Código](./04-patrones-codigo.md) - Patrones específicos
3. [07 - Integración Backend](./07-integracion-backend.md) - Conectar con API
4. [API - *](./api/) - Referencias específicas según necesidad

**Tiempo total:** ~45 minutos

---

### Para **Product Managers / Líderes Técnicos**

1. [00 - Plan de Implementación](./00-plan-implementacion.md) - Roadmap
2. [02 - Arquitectura](./02-arquitectura.md) - Decisiones técnicas
3. [06 - Roadmap](./06-roadmap.md) - Futuro del proyecto

**Tiempo total:** ~30 minutos

---

## =€ Quick Start

```bash
# 1. Clonar e instalar
cd frontend
npm install

# 2. Configurar variables de entorno
cp .env.example .env
# Editar .env con URL del backend

# 3. Iniciar dev server
npm run dev

# 4. Abrir en navegador
# http://localhost:5173
```

**Documentación completa:** [01 - Setup Inicial](./01-setup-inicial.md)

---

## =Ë Comandos Útiles

```bash
# Desarrollo
npm run dev                    # Dev server (localhost:5173)
npm run build                  # Build para producción
npm run preview                # Preview del build

# Calidad de código
npm run lint                   # ESLint
npx tsc --noEmit               # TypeScript check

# shadcn/ui
npx shadcn@latest add button   # Agregar componente
npx shadcn@latest               # Ver componentes disponibles

# Otros
npm install <package>          # Agregar dependencia
npm install -D <package>       # Agregar dev dependency
```

---

## =à Stack Tecnológico

| Categoría | Tecnología | Versión | Documentación |
|-----------|-----------|---------|---------------|
| **Framework** | React | 19.1 | [Docs](https://react.dev) |
| **Build Tool** | Vite | 7.0 | [Docs](https://vitejs.dev) |
| **Lenguaje** | TypeScript | 5.7 | [Docs](https://www.typescriptlang.org) |
| **Routing** | React Router | 7.1 | [Docs](https://reactrouter.com) |
| **Estado Global** | Zustand | 5.0 | [Docs](https://zustand-demo.pmnd.rs) |
| **UI Components** | shadcn/ui | latest | [Docs](https://ui.shadcn.com) |
| **Estilos** | Tailwind CSS | 4.0 | [Docs](https://tailwindcss.com) |
| **Formularios** | react-hook-form | 7.54 | [Docs](https://react-hook-form.com) |
| **Validación** | Zod | 3.24 | [Docs](https://zod.dev) |
| **HTTP Client** | Axios | 1.7 | [Docs](https://axios-http.com) |
| **Notifications** | Sonner | 2.0 | [Docs](https://sonner.emilkowal.ski) |
| **Dark Mode** | next-themes | 0.4 | [Docs](https://github.com/pacocoursey/next-themes) |

---

## =Â Estructura de la Documentación

```
frontend/docs/
   README.md                         # Este archivo (índice)
   00-plan-implementacion.md         # Roadmap y fases
   01-setup-inicial.md               # Configuración inicial
   02-arquitectura.md                # Arquitectura del proyecto
   03-features-y-componentes.md      # Features implementados
   04-patrones-codigo.md             # ( Patrones del stack
   05-convenciones.md                # ( Estándares de código
   06-roadmap.md                     # Roadmap futuro
   07-integracion-backend.md         # ( Integración con API
   api/                              # ( Especificaciones de API
       clientes.md                   # API de clientes
       cotizaciones.md               # API de cotizaciones
       precios.md                    # API de precios
```

---

## = Enlaces Relacionados

### Documentación del Backend

- **Backend README:** `../../backend/README.md`
- **API del Backend:** `../../backend/contexto/api.md`
- **Arquitectura Hexagonal:** `../../backend/contexto/implementacion/01-estructura-proyecto.md`

### CLAUDE.md (Guía Rápida)

- **Frontend CLAUDE.md:** `../CLAUDE.md`
- **Raíz CLAUDE.md:** `../../CLAUDE.md`

---

## =¡ Tips para Mantener esta Documentación

### Cuando Agregar un Nuevo Feature

1. Actualizar `03-features-y-componentes.md` con el nuevo módulo
2. Si tiene API nueva, crear `api/nombre-feature.md`
3. Actualizar el roadmap en `06-roadmap.md`
4. Actualizar este README.md con el nuevo documento

### Cuando Cambiar Patrones de Código

1. Actualizar `04-patrones-codigo.md` con el nuevo patrón
2. Actualizar `05-convenciones.md` si aplica
3. Notificar al equipo del cambio

### Cuando Actualizar Integraciones

1. Actualizar `07-integracion-backend.md`
2. Actualizar especificaciones en `api/*.md` según corresponda

---

## =Ý Estado Actual del Proyecto

** MVP COMPLETADO (Fase 3 - Octubre 2025)**

**Features implementadas:**
-  Layout responsivo con sidebar y dark mode
-  Módulo Clientes (CRUD completo)
-  Módulo Cotizaciones (crear y consultar)
-  Integración completa con backend Go
-  Validaciones con Zod
-  Estado global con Zustand
-  UI moderna con shadcn/ui + Tailwind

**Próximas fases:**
- = Fase 4: Autenticación (Supabase Auth)
- = Fase 5: Exportación PDF, email, WhatsApp
- = Fase 6: Optimizaciones y tests E2E

---

## > Contribuir a la Documentación

Si encuentras algo que falta o está desactualizado:

1. Actualiza el documento correspondiente
2. Asegúrate de que los links estén funcionando
3. Actualiza este README.md si es necesario
4. Sigue el mismo formato y estilo que los documentos existentes

---

**( Esta documentación fue reestructurada el 6 de octubre de 2025 para mejorar la navegabilidad y eliminar duplicación con CLAUDE.md**

**=Ö Para una guía rápida de comandos y patrones, consulta:** `../CLAUDE.md`
