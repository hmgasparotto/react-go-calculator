import { describe, expect, it } from 'vitest';
import { operationsFixture, unplacedOperation } from '../../../test/fixtures';
import { KEYPAD_LAYOUT, keyForKeyboard, resolveKeypad, type ResolvedKey } from './keypad';

function operationKeys(rows: ResolvedKey[][]) {
  return rows.flat().filter((k) => k.kind === 'operation');
}

describe('resolveKeypad', () => {
  it('places every operation the service returns today', () => {
    const keypad = resolveKeypad(KEYPAD_LAYOUT, operationsFixture);
    expect(keypad.missing).toEqual([]);
    expect(keypad.unplaced).toEqual([]);
    expect(operationKeys(keypad.rows).map((k) => k.operation?.label)).toEqual([
      '√',
      '^',
      '%',
      '÷',
      '×',
      '−',
      '+',
    ]);
  });

  it('keeps every row four keys wide', () => {
    expect(KEYPAD_LAYOUT.every((row) => row.length === 4)).toBe(true);
  });

  it('gives the minus key negation as its prefix alternative', () => {
    const minus = operationKeys(resolveKeypad(KEYPAD_LAYOUT, operationsFixture).rows).find(
      (k) => k.id === 'sub',
    );
    expect(minus?.prefixAlternative?.id).toBe('neg');
  });

  it('reports ids the API does not return', () => {
    const keypad = resolveKeypad(
      KEYPAD_LAYOUT,
      operationsFixture.filter((op) => op.id !== 'div'),
    );
    expect(keypad.missing).toEqual(['div']);
    expect(operationKeys(keypad.rows).find((k) => k.id === 'div')?.operation).toBeNull();
  });

  it('lists operations the layout does not place', () => {
    const keypad = resolveKeypad(KEYPAD_LAYOUT, [...operationsFixture, unplacedOperation]);
    expect(keypad.unplaced).toEqual([unplacedOperation]);
  });

  it('reports nothing missing before operations load', () => {
    const keypad = resolveKeypad(KEYPAD_LAYOUT, null);
    expect(keypad.missing).toEqual([]);
    expect(operationKeys(keypad.rows).every((k) => k.operation === null)).toBe(true);
  });
});

describe('keyForKeyboard', () => {
  const keypad = resolveKeypad(KEYPAD_LAYOUT, [
    ...operationsFixture,
    { ...unplacedOperation, symbol: '!' },
  ]);

  it.each([
    ['7', { kind: 'digit', digit: '7' }],
    ['.', { kind: 'decimalPoint' }],
    [',', { kind: 'decimalPoint' }],
    ['(', { kind: 'openParen' }],
    [')', { kind: 'closeParen' }],
    ['Enter', { kind: 'evaluate' }],
    ['=', { kind: 'evaluate' }],
    ['Backspace', { kind: 'backspace' }],
    ['Escape', { kind: 'clear' }],
  ])('%s', (key, want) => {
    expect(keyForKeyboard(key, keypad)).toEqual(want);
  });

  it('matches operators by their API symbol', () => {
    expect(keyForKeyboard('*', keypad)).toMatchObject({ kind: 'operation', id: 'mul' });
    expect(keyForKeyboard('/', keypad)).toMatchObject({ kind: 'operation', id: 'div' });
    expect(keyForKeyboard('-', keypad)).toMatchObject({ kind: 'operation', id: 'sub' });
    expect(keyForKeyboard('^', keypad)).toMatchObject({ kind: 'operation', id: 'pow' });
    expect(keyForKeyboard('%', keypad)).toMatchObject({ kind: 'operation', id: 'pct' });
  });

  it('finds unplaced operations too', () => {
    expect(keyForKeyboard('!', keypad)).toMatchObject({ kind: 'operation', id: 'cbrt' });
  });

  it('ignores other keys', () => {
    expect(keyForKeyboard('a', keypad)).toBeNull();
    expect(keyForKeyboard('Shift', keypad)).toBeNull();
  });
});
