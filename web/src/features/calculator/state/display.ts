import { formatForDisplay } from './format';
import type { CalculatorState } from './reducer';
import { closeParens, toExpression, tokensInSpan, type Token } from './tokens';

/** One token of the expression line, as shown. */
export interface DisplayToken {
  label: string;
  /** Part of the expression the last error points at. */
  highlighted: boolean;
}

/** What the display shows for a state. */
export interface DisplayModel {
  /** The expression line (small, above the main line). */
  expression: DisplayToken[];
  /** The main line: the expression being typed, the result or the error. */
  main: string;
  /** Exact value behind a shortened result, when it differs from main. */
  exact: string | null;
  tone: 'normal' | 'result' | 'error';
}

export function tokenLabel(token: Token): string {
  switch (token.type) {
    case 'number':
      return token.fromResult ? formatForDisplay(token.text) : token.text;
    case 'operation':
      return token.operation.label;
    case 'open':
      return '(';
    case 'close':
      return ')';
  }
}

export function displayModel(state: CalculatorState): DisplayModel {
  const labels = state.tokens.map(tokenLabel);
  const plain = (): DisplayToken[] => labels.map((label) => ({ label, highlighted: false }));

  switch (state.status) {
    case 'result': {
      const exact = state.result ?? '';
      const main = formatForDisplay(exact);
      return {
        expression: [...plain(), { label: '=', highlighted: false }],
        main,
        exact: main === exact ? null : exact,
        tone: 'result',
      };
    }
    case 'error': {
      // Show what was sent, which is what the error's position refers to.
      const sent = closeParens(state.tokens);
      const span = state.error?.span ?? null;
      const hit = span ? tokensInSpan(toExpression(sent).spans, span) : new Set<number>();
      return {
        expression: sent.map((token, index) => ({
          label: tokenLabel(token),
          highlighted: hit.has(index),
        })),
        main: state.error?.message ?? '',
        exact: null,
        tone: 'error',
      };
    }
    default:
      return {
        expression: [],
        main: labels.length > 0 ? labels.join(' ') : '0',
        exact: null,
        tone: 'normal',
      };
  }
}
