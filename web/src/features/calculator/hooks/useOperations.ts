import { useCallback, useEffect, useState } from 'react';
import type { Operation } from '../../../api/client';
import { fetchOperations } from '../../../api/calculator';

export type OperationsState =
  | { status: 'loading'; operations: null }
  | { status: 'ready'; operations: Operation[] }
  | { status: 'error'; operations: null };

/** Loads the supported operations once, with a retry for failures. */
export function useOperations(): OperationsState & { retry: () => void } {
  const [state, setState] = useState<OperationsState>({ status: 'loading', operations: null });
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    fetchOperations(controller.signal)
      .then((operations) => setState({ status: 'ready', operations }))
      .catch(() => {
        if (!controller.signal.aborted) setState({ status: 'error', operations: null });
      });
    return () => controller.abort();
  }, [attempt]);

  const retry = useCallback(() => {
    setState({ status: 'loading', operations: null });
    setAttempt((n) => n + 1);
  }, []);

  return { ...state, retry };
}
