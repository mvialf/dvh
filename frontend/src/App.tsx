import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { Toaster } from '@/components/ui/sonner';
import { Layout } from '@/components/shared/Layout';
import HomePage from '@/pages/HomePage';
import NotFoundPage from '@/pages/NotFoundPage';
import { ClientesPage, ClienteDetailPage, ClienteFormPage } from '@/features/clientes/pages';
import { CotizacionesPage, NuevaCotizacionPage, CotizacionDetailPage } from '@/features/cotizaciones/pages';

function App() {
  return (
    <BrowserRouter>
      <Routes>
        {/* Layout routes with sidebar */}
        <Route path="/" element={<Layout />}>
          <Route index element={<HomePage />} />

          {/* Clientes routes */}
          <Route path="clientes">
            <Route index element={<ClientesPage />} />
            <Route path="nuevo" element={<ClienteFormPage />} />
            <Route path=":id" element={<ClienteDetailPage />} />
            <Route path=":id/editar" element={<ClienteFormPage />} />
          </Route>

          {/* Cotizaciones routes */}
          <Route path="cotizaciones">
            <Route index element={<CotizacionesPage />} />
            <Route path="nueva" element={<NuevaCotizacionPage />} />
            <Route path=":id" element={<CotizacionDetailPage />} />
          </Route>

          {/* Precios routes (placeholder for FASE 4) */}
          <Route path="precios" element={<div className="p-8">Módulo Precios - Próximamente</div>} />
        </Route>

        {/* 404 route (without layout) */}
        <Route path="*" element={<NotFoundPage />} />
      </Routes>

      {/* Toast notifications */}
      <Toaster />
    </BrowserRouter>
  );
}

export default App;
