import { describe, expect, it } from 'vitest';
import { fixtureOperation } from '../../../test/fixtures';
import { closeParens, openParens, toExpression, tokensInSpan, type Token } from './tokens';

const num = (text: string): Token => ({ type: 'number', text, fromResult: false });
const op = (id: string): Token => ({ type: 'operation', operation: fixtureOperation(id) });

describe('toExpression', () => {
  it('joins canonical symbols with spaces and records each token span', () => {
    const { text, spans } = toExpression([
      num('12'),
      op('mul'),
      { type: 'open' },
      num('3.5'),
      op('sub'),
      num('1'),
      { type: 'close' },
    ]);
    expect(text).toBe('12 * ( 3.5 - 1 )');
    expect(spans).toEqual([
      { start: 0, end: 2 },
      { start: 3, end: 4 },
      { start: 5, end: 6 },
      { start: 7, end: 10 },
      { start: 11, end: 12 },
      { start: 13, end: 14 },
      { start: 15, end: 16 },
    ]);
  });

  it('uses symbols, not labels', () => {
    expect(toExpression([num('6'), op('div'), op('neg'), num('2')]).text).toBe('6 / - 2');
  });

  it('writes functions, powers and percentages with their symbols', () => {
    expect(
      toExpression([
        op('sqrt'),
        { type: 'open' },
        num('2'),
        { type: 'close' },
        op('pow'),
        num('50'),
        op('pct'),
      ]).text,
    ).toBe('sqrt ( 2 ) ^ 50 %');
  });

  it('drops a trailing decimal point', () => {
    expect(toExpression([num('1.'), op('add'), num('0.')]).text).toBe('1 + 0');
  });

  it('counts spans in code points', () => {
    const weird = { ...fixtureOperation('sqrt'), symbol: '√' };
    const { spans } = toExpression([{ type: 'operation', operation: weird }, num('4')]);
    expect(spans).toEqual([
      { start: 0, end: 1 },
      { start: 2, end: 3 },
    ]);
  });
});

describe('tokensInSpan', () => {
  const spans = toExpression([
    num('1'),
    op('div'),
    { type: 'open' },
    num('2'),
    op('sub'),
    num('2'),
    { type: 'close' },
  ]).spans;

  it('finds every token the span overlaps', () => {
    expect([...tokensInSpan(spans, { start: 4, end: 13 })]).toEqual([2, 3, 4, 5, 6]);
  });

  it('marks nothing for an empty span', () => {
    expect(tokensInSpan(spans, { start: 3, end: 3 }).size).toBe(0);
  });
});

describe('parentheses', () => {
  it('counts and closes unclosed parentheses', () => {
    const tokens: Token[] = [{ type: 'open' }, { type: 'open' }, num('1'), { type: 'close' }];
    expect(openParens(tokens)).toBe(1);
    expect(toExpression(closeParens(tokens)).text).toBe('( ( 1 ) )');
  });

  it.each<[string, Token[]]>([
    ['an open parenthesis', [{ type: 'open' }]],
    ['an operator', [{ type: 'open' }, num('1'), op('add')]],
  ])('does not close an expression that ends in %s', (_, tokens) => {
    expect(closeParens(tokens)).toEqual(tokens);
  });
});
