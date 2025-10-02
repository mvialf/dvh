export function Header() {
  return (
    <header className="h-16 bg-white border-b px-6 flex items-center justify-between">
      <div className="text-sm text-muted-foreground">
        Sistema de Gestión de Cotizaciones DVH
      </div>
      <div className="flex items-center gap-4">
        {/* Futuro: User menu, notifications */}
      </div>
    </header>
  );
}
