import type { Operation } from '../../../api/client';

/**
 * The fixed keypad layout (ADR-0005). Operation keys name an operation id;
 * their labels and symbols come from GET /v1/operations.
 */
export type KeySpec =
  | { kind: 'digit'; digit: string }
  | { kind: 'decimalPoint' }
  | { kind: 'openParen' }
  | { kind: 'closeParen' }
  | { kind: 'clear' }
  | { kind: 'backspace' }
  | { kind: 'evaluate' }
  /** An empty slot that keeps the grid aligned. */
  | { kind: 'blank' }
  | {
      kind: 'operation';
      id: string;
      /** Prefix operation the key enters where no operand precedes it. */
      prefixId?: string;
    };

const digit = (d: string): KeySpec => ({ kind: 'digit', digit: d });
const operation = (id: string, prefixId?: string): KeySpec =>
  prefixId === undefined ? { kind: 'operation', id } : { kind: 'operation', id, prefixId };

export const KEYPAD_LAYOUT: readonly (readonly KeySpec[])[] = [
  [operation('sqrt'), operation('pow'), operation('pct'), { kind: 'blank' }],
  [{ kind: 'clear' }, { kind: 'openParen' }, { kind: 'closeParen' }, operation('div')],
  [digit('7'), digit('8'), digit('9'), operation('mul')],
  [digit('4'), digit('5'), digit('6'), operation('sub', 'neg')],
  [digit('1'), digit('2'), digit('3'), operation('add')],
  [{ kind: 'backspace' }, digit('0'), { kind: 'decimalPoint' }, { kind: 'evaluate' }],
];

/** A key with its operation metadata looked up. */
export type ResolvedKey =
  | Exclude<KeySpec, { kind: 'operation' }>
  | {
      kind: 'operation';
      id: string;
      /** null while operations are not loaded, or when the API lacks the id. */
      operation: Operation | null;
      prefixAlternative: Operation | null;
    };

export interface ResolvedKeypad {
  rows: ResolvedKey[][];
  /** Operations the API returns that the layout does not place. */
  unplaced: Operation[];
  /** Ids the layout places that the API does not return. */
  missing: string[];
}

/**
 * Looks up the layout's operation ids in the API's operations. With
 * operations null (not loaded yet), operation keys resolve to null and
 * nothing is reported missing.
 */
export function resolveKeypad(
  layout: readonly (readonly KeySpec[])[],
  operations: readonly Operation[] | null,
): ResolvedKeypad {
  const byId = new Map((operations ?? []).map((op) => [op.id, op]));
  const placed = new Set<string>();
  const missing: string[] = [];

  const lookup = (id: string): Operation | null => {
    placed.add(id);
    const found = byId.get(id) ?? null;
    if (found === null && operations !== null) missing.push(id);
    return found;
  };

  const rows = layout.map((row) =>
    row.map((key): ResolvedKey => {
      if (key.kind !== 'operation') return key;
      return {
        kind: 'operation',
        id: key.id,
        operation: lookup(key.id),
        prefixAlternative: key.prefixId === undefined ? null : lookup(key.prefixId),
      };
    }),
  );

  const unplaced = (operations ?? []).filter((op) => !placed.has(op.id));
  return { rows, unplaced, missing };
}

/** The key a keyboard key stands for, if any. */
export function keyForKeyboard(key: string, keypad: ResolvedKeypad): ResolvedKey | null {
  if (/^[0-9]$/.test(key)) return { kind: 'digit', digit: key };
  switch (key) {
    case '.':
    case ',':
      return { kind: 'decimalPoint' };
    case '(':
      return { kind: 'openParen' };
    case ')':
      return { kind: 'closeParen' };
    case 'Enter':
    case '=':
      return { kind: 'evaluate' };
    case 'Backspace':
      return { kind: 'backspace' };
    case 'Escape':
    case 'Delete':
      return { kind: 'clear' };
  }

  // Operators are matched by the symbol the API gives them, keypad first so
  // that "-" is the subtraction key (which also negates).
  for (const row of keypad.rows) {
    for (const k of row) {
      if (k.kind === 'operation' && k.operation?.symbol === key) return k;
    }
  }
  const extra = keypad.unplaced.find((op) => op.symbol === key);
  return extra
    ? { kind: 'operation', id: extra.id, operation: extra, prefixAlternative: null }
    : null;
}
