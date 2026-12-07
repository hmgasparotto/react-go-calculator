import type { Operation, Span } from '../../../api/client';

/**
 * One element of the expression being typed. Numbers are kept as the text
 * the user typed (or the exact result of a previous calculation); operations
 * carry their API metadata, so symbols and labels never come from frontend
 * constants.
 */
export type Token =
  | { type: 'number'; text: string; fromResult: boolean }
  | { type: 'operation'; operation: Operation }
  | { type: 'open' }
  | { type: 'close' };

/** Canonical expression text, and where each token sits in it. */
export interface Expression {
  text: string;
  /** Span of each token, in Unicode code points, parallel to the tokens. */
  spans: Span[];
}

/** Builds the canonical expression string sent to the API. */
export function toExpression(tokens: readonly Token[]): Expression {
  let text = '';
  let length = 0;
  const spans: Span[] = [];
  tokens.forEach((token, index) => {
    if (index > 0) {
      text += ' ';
      length += 1;
    }
    const part = canonical(token);
    const start = length;
    text += part;
    length += [...part].length;
    spans.push({ start, end: length });
  });
  return { text, spans };
}

function canonical(token: Token): string {
  switch (token.type) {
    case 'number':
      // A number still being typed may end in a decimal point ("1."), which
      // the canonical syntax does not accept; it means the same as "1".
      return token.text.endsWith('.') ? token.text.slice(0, -1) : token.text;
    case 'operation':
      return token.operation.symbol;
    case 'open':
      return '(';
    case 'close':
      return ')';
  }
}

/** Indexes of the tokens that overlap span. Empty spans mark no token. */
export function tokensInSpan(spans: readonly Span[], span: Span): Set<number> {
  const hit = new Set<number>();
  spans.forEach((s, index) => {
    if (s.start < span.end && span.start < s.end) hit.add(index);
  });
  return hit;
}

/** Number of parentheses opened and not yet closed. */
export function openParens(tokens: readonly Token[]): number {
  let depth = 0;
  for (const token of tokens) {
    if (token.type === 'open') depth += 1;
    else if (token.type === 'close') depth -= 1;
  }
  return depth;
}

/**
 * Appends the closing parentheses the user left out. An expression that ends
 * in "(" or an operator is left alone: closing it would only make the service
 * report a parenthesis the user never typed.
 */
export function closeParens(tokens: readonly Token[]): Token[] {
  const missing = endsInOperand(tokens) ? Math.max(0, openParens(tokens)) : 0;
  return [...tokens, ...Array.from({ length: missing }, (): Token => ({ type: 'close' }))];
}

function endsInOperand(tokens: readonly Token[]): boolean {
  const last = tokens.at(-1);
  if (last === undefined) return false;
  if (last.type === 'operation') {
    return last.operation.kind === 'postfix' || last.operation.kind === 'constant';
  }
  return last.type !== 'open';
}

/** Removes the decimal point from numbers that were left as "1.". */
export function trimDecimalPoints(tokens: readonly Token[]): Token[] {
  return tokens.map((token) =>
    token.type === 'number' ? { ...token, text: canonical(token) } : token,
  );
}
