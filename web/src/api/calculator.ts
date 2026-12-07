import { apiClient, type Operation, type Problem, type Span } from './client';

/** Lists the operations the service supports. Throws when it cannot. */
export async function fetchOperations(signal: AbortSignal): Promise<Operation[]> {
  const { data } = await apiClient.GET('/v1/operations', { signal });
  if (!data) throw new Error('could not load the operations');
  return data.operations;
}

/** Outcome of an evaluation, ready for display. */
export type EvaluateOutcome =
  { ok: true; result: string } | { ok: false; message: string; span: Span | null };

const UNAVAILABLE = 'The calculator service is unavailable. Try again.';

/**
 * Evaluates an expression in canonical syntax. Failures are returned as a
 * user-facing message, plus the offending span of the expression when the
 * service reports one. Aborting the signal rejects the promise.
 */
export async function evaluateExpression(
  expression: string,
  signal: AbortSignal,
): Promise<EvaluateOutcome> {
  try {
    const { data, error, response } = await apiClient.POST('/v1/evaluate', {
      body: { expression },
      signal,
    });
    if (data) return { ok: true, result: data.result };
    return {
      ok: false,
      message: problemMessage(response.status, error),
      span: error?.position ?? null,
    };
  } catch (err) {
    if (signal.aborted) throw err;
    return { ok: false, message: UNAVAILABLE, span: null };
  }
}

function problemMessage(status: number, problem: Problem | undefined): string {
  switch (status) {
    case 422:
      return sentence(problem?.detail ?? 'The expression is not valid.');
    case 429:
      return 'Too many requests. Wait a moment and try again.';
    case 503:
      return 'The calculation took too long. Try again.';
    default:
      return status >= 500 ? UNAVAILABLE : 'The calculation could not be sent. Try again.';
  }
}

/** Capitalizes the first letter and ends with a period. */
function sentence(text: string): string {
  const trimmed = text.trim();
  const capitalized = trimmed.charAt(0).toUpperCase() + trimmed.slice(1);
  return /[.!?]$/.test(capitalized) ? capitalized : `${capitalized}.`;
}
