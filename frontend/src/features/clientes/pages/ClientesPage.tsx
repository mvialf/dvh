import { ClientesList } from '../components';

/**
 * Página principal del módulo de Clientes
 * Muestra la lista completa con búsqueda
 */
export default function ClientesPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold">Clientes</h1>
        <p className="text-muted-foreground mt-2">
          Gestiona tu base de clientes
        </p>
      </div>

      <ClientesList />
    </div>
  );
}
