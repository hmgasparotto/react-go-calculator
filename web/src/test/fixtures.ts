import type { Operation } from '../api/client';

/** The operations the calculator service returns today (GET /v1/operations). */
export const operationsFixture: Operation[] = [
  {
    id: 'add',
    kind: 'infix',
    symbol: '+',
    label: '+',
    precedence: 1,
    associativity: 'left',
    category: 'basic',
  },
  {
    id: 'sub',
    kind: 'infix',
    symbol: '-',
    label: '−',
    precedence: 1,
    associativity: 'left',
    category: 'basic',
  },
  {
    id: 'mul',
    kind: 'infix',
    symbol: '*',
    label: '×',
    precedence: 2,
    associativity: 'left',
    category: 'basic',
  },
  {
    id: 'div',
    kind: 'infix',
    symbol: '/',
    label: '÷',
    precedence: 2,
    associativity: 'left',
    category: 'basic',
  },
  { id: 'neg', kind: 'prefix', symbol: '-', label: '−', precedence: 3, category: 'basic' },
  {
    id: 'pow',
    kind: 'infix',
    symbol: '^',
    label: '^',
    precedence: 4,
    associativity: 'right',
    category: 'advanced',
  },
  { id: 'sqrt', kind: 'function', symbol: 'sqrt', label: '√', arity: 1, category: 'advanced' },
  { id: 'pct', kind: 'postfix', symbol: '%', label: '%', precedence: 5, category: 'advanced' },
];

/** Looks up an operation of the fixture by id. */
export function fixtureOperation(id: string): Operation {
  const found = operationsFixture.find((op) => op.id === id);
  if (!found) throw new Error(`no fixture operation ${id}`);
  return found;
}

/** A function the keypad layout does not place, for "more functions" tests. */
export const unplacedOperation: Operation = {
  id: 'cbrt',
  kind: 'function',
  symbol: 'cbrt',
  label: '∛',
  arity: 1,
  category: 'advanced',
};
