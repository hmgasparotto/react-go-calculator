import { useEffect, useState } from 'react';
import { apiClient } from '../../../api/client';

export type ServiceHealth = 'checking' | 'ok' | 'unavailable';

/** Checks once whether the calculator service is reachable. */
export function useServiceHealth(): ServiceHealth {
  const [health, setHealth] = useState<ServiceHealth>('checking');

  useEffect(() => {
    const controller = new AbortController();
    apiClient
      .GET('/healthz', { signal: controller.signal })
      .then(({ data }) => setHealth(data?.status === 'ok' ? 'ok' : 'unavailable'))
      .catch(() => {
        if (!controller.signal.aborted) setHealth('unavailable');
      });
    return () => controller.abort();
  }, []);

  return health;
}
