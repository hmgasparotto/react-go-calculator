import { describe, expect, it } from 'vitest';
import { fixtureOperation } from '../../../test/fixtures';
import { displayModel } from './display';
import {
  calculatorReducer,
  canEvaluate,
  initialState,
  type CalculatorAction,
  type CalculatorState,
} from './reducer';
import { toExpression } from './tokens';

const d = (digit: string): CalculatorAction => ({ type: 'digit', digit });
const op = (id: string): CalculatorAction => ({
  type: 'operation',
  operation: fixtureOperation(id),
});
// The keypad's minus key: subtraction, or negation where no operand precedes.
const minus: CalculatorAction = {
  type: 'operation',
  operation: fixtureOperation('sub'),
  prefixAlternative: fixtureOperation('neg'),
};
const dot: CalculatorAction = { type: 'decimalPoint' };
const open: CalculatorAction = { type: 'openParen' };
const close: CalculatorAction = { type: 'closeParen' };
const back: CalculatorAction = { type: 'backspace' };

function run(actions: CalculatorAction[], from: CalculatorState = initialState): CalculatorState {
  return actions.reduce(calculatorReducer, from);
}

/** The canonical expression the state would send. */
function expr(state: CalculatorState): string {
  return toExpression(state.tokens).text;
}

describe('calculatorReducer: typing', () => {
  it.each<[string, CalculatorAction[], string]>([
    ['digits form a number', [d('1'), d('2'), d('3')], '123'],
    ['a leading zero is replaced', [d('0'), d('7')], '7'],
    ['the decimal point starts with 0', [dot, d('5')], '0.5'],
    ['a second decimal point is ignored', [d('1'), dot, d('2'), dot, d('3')], '1.23'],
    ['operators between numbers', [d('2'), op('add'), d('3'), op('mul'), d('4')], '2 + 3 * 4'],
    ['a second operator replaces the first', [d('2'), op('add'), op('mul'), d('3')], '2 * 3'],
    ['an operator at the start is ignored', [op('mul'), d('3')], '3'],
    ['minus at the start negates', [minus, d('3')], '- 3'],
    ['minus after an operator negates', [d('2'), op('mul'), minus, d('3')], '2 * - 3'],
    ['minus after a number subtracts', [d('2'), minus, d('3')], '2 - 3'],
    [
      'an operator replaces an operator and its negation',
      [d('2'), op('mul'), minus, op('add'), d('3')],
      '2 + 3',
    ],
    ['an operator after a leading negation is ignored', [minus, op('add'), d('3')], '- 3'],
    ['minus after a negation is ignored', [minus, minus, d('3')], '- 3'],
    ['parentheses', [open, d('1'), op('add'), d('2'), close, op('mul'), d('3')], '( 1 + 2 ) * 3'],
    ['a closing parenthesis needs an open one', [d('1'), close], '1'],
    ['a closing parenthesis needs an operand', [open, d('1'), op('add'), close], '( 1 +'],
    ['no implicit multiplication', [d('2'), open, d('3')], '23'],
    ['no digits right after a parenthesis', [open, d('1'), close, d('2')], '( 1 )'],
    ['functions open their parenthesis', [op('sqrt'), d('4'), close], 'sqrt ( 4 )'],
    ['a function after an operator', [d('2'), op('mul'), op('sqrt'), d('9')], '2 * sqrt ( 9'],
    ['no function right after a number', [d('2'), op('sqrt')], '2'],
    ['powers', [d('2'), op('pow'), minus, d('3')], '2 ^ - 3'],
    [
      'percent after a number',
      [d('2'), d('0'), d('0'), op('add'), d('1'), d('0'), op('pct')],
      '200 + 10 %',
    ],
    [
      'percent after a parenthesis',
      [open, d('1'), close, op('pct'), op('mul'), d('3')],
      '( 1 ) % * 3',
    ],
    ['percent needs an operand', [op('pct'), d('5'), op('add'), op('pct')], '5 +'],
    ['no digits right after percent', [d('5'), op('pct'), d('2')], '5 %'],
  ])('%s', (_, actions, want) => {
    expect(expr(run(actions))).toBe(want);
  });

  it('backspace removes the last character, then whole tokens', () => {
    const state = run([d('1'), d('2'), op('add'), d('3'), d('4')]);
    expect(expr(run([back], state))).toBe('12 + 3');
    expect(expr(run([back, back], state))).toBe('12 +');
    expect(expr(run([back, back, back], state))).toBe('12');
    expect(run([back, back, back, back, back, back], state).tokens).toEqual([]);
  });

  it('clear resets everything', () => {
    expect(run([d('1'), op('add'), { type: 'clear' }])).toEqual(initialState);
  });
});

describe('calculatorReducer: evaluation', () => {
  const typed = run([open, d('2'), op('add'), d('3')]);

  it('waits for the answer, then shows the parentheses closed', () => {
    const evaluating = run([{ type: 'evaluateStarted' }], typed);
    expect(evaluating.status).toBe('evaluating');
    expect(expr(evaluating)).toBe('( 2 + 3');
    const done = run([{ type: 'evaluateSucceeded', result: '5' }], evaluating);
    expect(expr(done)).toBe('( 2 + 3 )');
  });

  it('keeps the expression as typed after a failure', () => {
    const failed = run(
      [{ type: 'evaluateStarted' }, { type: 'evaluateFailed', message: 'No.', span: null }],
      typed,
    );
    expect(expr(run([d('4')], failed))).toBe('( 2 + 34');
  });

  it('drops a trailing decimal point from the evaluated expression', () => {
    const state = run([
      d('1'),
      dot,
      { type: 'evaluateStarted' },
      { type: 'evaluateSucceeded', result: '1' },
    ]);
    expect(displayModel(state).expression.map((t) => t.label)).toEqual(['1', '=']);
  });

  it('ignores input while evaluating, except clear', () => {
    const evaluating = run([{ type: 'evaluateStarted' }], typed);
    expect(run([d('9'), op('mul'), back], evaluating)).toBe(evaluating);
    expect(run([{ type: 'clear' }], evaluating)).toEqual(initialState);
  });

  it('shows the result', () => {
    const state = run(
      [{ type: 'evaluateStarted' }, { type: 'evaluateSucceeded', result: '5' }],
      typed,
    );
    expect(state.status).toBe('result');
    expect(state.result).toBe('5');
    expect(canEvaluate(state)).toBe(false);
  });

  it('ignores an answer that arrives after clear', () => {
    const state = run(
      [{ type: 'evaluateStarted' }, { type: 'clear' }, { type: 'evaluateSucceeded', result: '5' }],
      typed,
    );
    expect(state).toEqual(initialState);
  });

  it('continues from the exact result with an operator', () => {
    const exact = '0.6666666666666666666666666666666667';
    const result = run([
      d('2'),
      op('div'),
      d('3'),
      { type: 'evaluateStarted' },
      { type: 'evaluateSucceeded', result: exact },
    ]);
    const next = run([op('mul'), d('3')], result);
    expect(next.status).toBe('editing');
    expect(expr(next)).toBe(`${exact} * 3`);
    // The display shows the shortened value; the exact one is sent.
    expect(displayModel(next).main).toBe('0.66666666667 × 3');
  });

  it('continues from a result with a power or a percent, and restarts with a function', () => {
    const result = run([
      d('8'),
      { type: 'evaluateStarted' },
      { type: 'evaluateSucceeded', result: '8' },
    ]);
    expect(expr(run([op('pow'), d('2')], result))).toBe('8 ^ 2');
    expect(expr(run([op('pct')], result))).toBe('8 %');
    expect(expr(run([op('sqrt'), d('4')], result))).toBe('sqrt ( 4');
  });

  it('starts a new expression with a digit after a result', () => {
    const result = run([
      d('2'),
      { type: 'evaluateStarted' },
      { type: 'evaluateSucceeded', result: '2' },
    ]);
    expect(expr(run([d('7')], result))).toBe('7');
    expect(expr(run([minus, d('7')], result))).toBe('2 - 7');
  });

  it('a result cannot be edited digit by digit', () => {
    const result = run([
      d('2'),
      { type: 'evaluateStarted' },
      { type: 'evaluateSucceeded', result: '12' },
    ]);
    const continued = run([op('add'), back], result);
    expect(expr(run([d('3')], continued))).toBe('12');
    expect(run([back], continued).tokens).toEqual([]);
    expect(run([back], result)).toEqual(initialState);
  });

  it('keeps the expression after an error so it can be fixed', () => {
    const failed = run([
      d('1'),
      op('div'),
      d('0'),
      { type: 'evaluateStarted' },
      { type: 'evaluateFailed', message: 'Division by zero.', span: { start: 0, end: 5 } },
    ]);
    expect(failed.status).toBe('error');
    expect(canEvaluate(failed)).toBe(true);

    const fixed = run([back, d('4')], failed);
    expect(fixed.status).toBe('editing');
    expect(fixed.error).toBeNull();
    expect(expr(fixed)).toBe('1 / 4');
  });
});

describe('displayModel', () => {
  it('shows 0 when empty', () => {
    expect(displayModel(initialState)).toMatchObject({ main: '0', expression: [], tone: 'normal' });
  });

  it('shows labels, not symbols, while typing', () => {
    expect(displayModel(run([d('6'), op('div'), minus, d('2')])).main).toBe('6 ÷ − 2');
    expect(displayModel(run([op('sqrt'), d('4'), close, op('pct')])).main).toBe('√ ( 4 ) %');
  });

  it('shows the expression and the shortened result, keeping the exact value', () => {
    const exact = '0.6666666666666666666666666666666667';
    const model = displayModel(
      run([
        d('2'),
        op('div'),
        d('3'),
        { type: 'evaluateStarted' },
        { type: 'evaluateSucceeded', result: exact },
      ]),
    );
    expect(model.expression.map((t) => t.label)).toEqual(['2', '÷', '3', '=']);
    expect(model.main).toBe('0.66666666667');
    expect(model.exact).toBe(exact);
    expect(model.tone).toBe('result');
  });

  it('highlights the tokens an error points at', () => {
    const model = displayModel(
      run([
        d('1'),
        op('div'),
        open,
        d('2'),
        minus,
        d('2'),
        { type: 'evaluateStarted' },
        // "1 / ( 2 - 2 )": the service points at "( 2 - 2 )".
        { type: 'evaluateFailed', message: 'Division by zero.', span: { start: 4, end: 13 } },
      ]),
    );
    expect(model.tone).toBe('error');
    expect(model.main).toBe('Division by zero.');
    expect(model.expression.filter((t) => t.highlighted).map((t) => t.label)).toEqual([
      '(',
      '2',
      '−',
      '2',
      ')',
    ]);
  });
});
