import { useState, useEffect } from 'react';
import type {
  IPrecioVidrio,
  IPrecioSeparador,
  IPrecioPulido,
  IPrecioSello,
} from '@/types';
import { preciosApi } from '../api/precios.api';

interface PreciosData {
  vidrios: IPrecioVidrio[];
  separadores: IPrecioSeparador[];
  pulidos: IPrecioPulido[];
  sellos: IPrecioSello[];
}

export function usePrecios() {
  const [data, setData] = useState<PreciosData>({
    vidrios: [],
    separadores: [],
    pulidos: [],
    sellos: [],
  });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchPrecios = async () => {
    try {
      setLoading(true);
      setError(null);

      // Fetch todos los precios en paralelo
      const [vidrios, separadores, pulidos, sellos] = await Promise.all([
        preciosApi.getVidrios(),
        preciosApi.getSeparadores(),
        preciosApi.getPulidos(),
        preciosApi.getSellos(),
      ]);

      setData({ vidrios, separadores, pulidos, sellos });
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Error al cargar precios');
      console.error('Error fetching precios:', err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchPrecios();
  }, []);

  return {
    vidrios: data.vidrios,
    separadores: data.separadores,
    pulidos: data.pulidos,
    sellos: data.sellos,
    loading,
    error,
    refetch: fetchPrecios,
  };
}
