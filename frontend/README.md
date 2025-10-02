# DVHpro Frontend

Interfaz de usuario moderna para el sistema de gestión de cotizaciones DVH construida con React, TypeScript y shadcn/ui.

## 🚀 Estado del Proyecto

**📋 DOCUMENTACIÓN LISTA - PENDIENTE DE IMPLEMENTACIÓN**

Este directorio contiene la documentación completa para implementar el frontend. El código aún no está desarrollado.

## 📚 Documentación de Implementación

Toda la documentación detallada está en la carpeta `docs/`:

1. **[00-plan-implementacion.md](docs/00-plan-implementacion.md)** - Plan general y visión del proyecto
2. **[01-setup-inicial.md](docs/01-setup-inicial.md)** - Instalación y configuración inicial paso a paso
3. **[02-arquitectura.md](docs/02-arquitectura.md)** - Arquitectura y estructura de carpetas
4. **[03-features.md](docs/03-features.md)** - Features y funcionalidades a implementar
5. **[04-integracion-api.md](docs/04-integracion-api.md)** - Integración con el backend y manejo de datos
6. **[05-componentes-shadcn.md](docs/05-componentes-shadcn.md)** - Componentes UI y sistema de diseño
7. **[06-roadmap.md](docs/06-roadmap.md)** - Roadmap de implementación fase por fase

## 🎯 Quick Start (Una vez implementado)

```bash
# Instalar dependencias
npm install

# Configurar variables de entorno
cp .env.example .env.local

# Ejecutar en desarrollo
npm run dev

# Build para producción
npm run build
```

## 🛠️ Stack Tecnológico

- **Framework:** React 18
- **Build Tool:** Vite
- **Lenguaje:** TypeScript
- **UI Components:** shadcn/ui + Radix UI
- **Styling:** Tailwind CSS
- **Routing:** React Router v6
- **HTTP Client:** Axios
- **Forms:** React Hook Form + Zod
- **State Management:** Zustand (opcional)

## 📖 Cómo Empezar

1. Lee el [Plan de Implementación](docs/00-plan-implementacion.md) para entender la visión general
2. Sigue el [Setup Inicial](docs/01-setup-inicial.md) para crear el proyecto
3. Estudia la [Arquitectura](docs/02-arquitectura.md) antes de escribir código
4. Implementa las [Features](docs/03-features.md) siguiendo el [Roadmap](docs/06-roadmap.md)

## 🔗 Conexión con Backend

El frontend consume la API REST del backend que corre en:
- **Desarrollo:** http://localhost:8080/api/v1
- **Producción:** (por configurar)

Ver [Integración API](docs/04-integracion-api.md) para detalles completos.

## 📝 Convenciones de Código

- **Componentes:** PascalCase (`ClienteForm.tsx`)
- **Hooks:** camelCase con prefijo "use" (`useClientes.ts`)
- **Utilities:** camelCase (`formatCurrency.ts`)
- **Tipos:** PascalCase con prefijo "I" para interfaces (`ICliente`)
- **Constantes:** UPPER_SNAKE_CASE (`API_BASE_URL`)

## 🎨 Diseño

- **Tema:** Sistema de colores profesional (Zinc base)
- **Tipografía:** Inter (sistema de fuentes de shadcn/ui)
- **Espaciado:** Sistema de espaciado de Tailwind (4px base)
- **Responsive:** Mobile-first design

## 📂 Estructura del Proyecto (Planeada)

```
frontend/
├── src/
│   ├── components/       # Componentes reutilizables
│   ├── features/         # Features por módulo
│   │   ├── clientes/
│   │   └── cotizaciones/
│   ├── lib/              # Utilidades y configuración
│   ├── hooks/            # Custom hooks
│   ├── pages/            # Páginas/vistas
│   ├── types/            # Tipos TypeScript
│   └── App.tsx
├── docs/                 # Documentación
└── public/
```

## 🚦 Próximos Pasos

1. ✅ Documentación completa creada
2. ⏳ Ejecutar setup inicial (docs/01-setup-inicial.md)
3. ⏳ Implementar arquitectura base
4. ⏳ Crear componentes compartidos
5. ⏳ Implementar módulo de clientes
6. ⏳ Implementar módulo de cotizaciones

## 📄 Licencia

MIT
