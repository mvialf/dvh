import { useNavigate } from 'react-router-dom';
import { Users, FileText, DollarSign, Plus } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

export default function HomePage() {
  const navigate = useNavigate();

  const modules = [
    {
      title: 'Clientes',
      description: 'Gestiona tu base de clientes',
      icon: Users,
      path: '/clientes',
      color: 'text-blue-600',
    },
    {
      title: 'Cotizaciones',
      description: 'Crea y administra cotizaciones DVH',
      icon: FileText,
      path: '/cotizaciones',
      color: 'text-green-600',
    },
    {
      title: 'Precios',
      description: 'Consulta precios de materiales',
      icon: DollarSign,
      path: '/precios',
      color: 'text-purple-600',
    },
  ];

  return (
    <div className="space-y-8">
      {/* Header */}
      <div>
        <h1 className="text-3xl font-bold">Bienvenido a DVHpro</h1>
        <p className="text-muted-foreground mt-2">
          Sistema de gestión de cotizaciones para Doble Vidriado Hermético
        </p>
      </div>

      {/* Quick Actions */}
      <Card>
        <CardHeader>
          <CardTitle>Acciones Rápidas</CardTitle>
          <CardDescription>
            Accede directamente a las funciones más utilizadas
          </CardDescription>
        </CardHeader>
        <CardContent className="flex gap-4">
          <Button onClick={() => navigate('/clientes/nuevo')}>
            <Plus className="mr-2 h-4 w-4" />
            Nuevo Cliente
          </Button>
          <Button onClick={() => navigate('/cotizaciones/nueva')} variant="outline">
            <Plus className="mr-2 h-4 w-4" />
            Nueva Cotización
          </Button>
        </CardContent>
      </Card>

      {/* Module Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        {modules.map((module) => {
          const Icon = module.icon;
          return (
            <Card
              key={module.path}
              className="cursor-pointer hover:shadow-lg transition-shadow"
              onClick={() => navigate(module.path)}
            >
              <CardHeader>
                <Icon className={`h-12 w-12 ${module.color} mb-4`} />
                <CardTitle>{module.title}</CardTitle>
                <CardDescription>{module.description}</CardDescription>
              </CardHeader>
              <CardContent>
                <Button variant="ghost" className="w-full">
                  Ir a {module.title}
                </Button>
              </CardContent>
            </Card>
          );
        })}
      </div>
    </div>
  );
}
