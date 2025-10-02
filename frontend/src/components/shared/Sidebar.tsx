import { NavLink } from 'react-router-dom';
import { Home, Users, FileText, DollarSign } from 'lucide-react';
import { cn } from '@/lib/utils';

const navItems = [
  { to: '/', icon: Home, label: 'Inicio' },
  { to: '/clientes', icon: Users, label: 'Clientes' },
  { to: '/cotizaciones', icon: FileText, label: 'Cotizaciones' },
  { to: '/precios', icon: DollarSign, label: 'Precios' },
];

export function Sidebar() {
  return (
    <aside className="w-64 bg-white border-r p-4">
      <div className="mb-8">
        <h1 className="text-2xl font-bold">DVHpro</h1>
        <p className="text-sm text-muted-foreground">Sistema de Cotizaciones</p>
      </div>
      <nav className="space-y-1">
        {navItems.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end={item.to === '/'}
            className={({ isActive }) =>
              cn(
                'flex items-center gap-3 px-4 py-2 rounded-lg transition-colors',
                isActive
                  ? 'bg-primary text-primary-foreground'
                  : 'hover:bg-muted'
              )
            }
          >
            <item.icon className="h-5 w-5" />
            <span>{item.label}</span>
          </NavLink>
        ))}
      </nav>
    </aside>
  );
}
