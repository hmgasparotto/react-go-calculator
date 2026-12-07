import type { Operation, Span } from '../../../api/client';
import { closeParens, openParens, trimDecimalPoints, type Token } from './tokens';

/**
 * Keypad and display state machine. Pure: no React, no I/O. The hook that
 * owns it sends the expression to the API and reports back with the
 * evaluate* actions.
 */
export type Status = 'editing' | 'evaluating' | 'result' | 'error';

export interface CalculatorState {
  tokens: Token[];
  status: Status;
  /** Exact result of the last evaluation, when status is "result". */
  result: string | null;
  /** Why the last evaluation failed, when status is "error". */
  error: { message: string; span: Span | null } | null;
}

export type CalculatorAction =
  | { type: 'digit'; digit: string }
  | { type: 'decimalPoint' }
  | {
      type: 'operation';
      operation: Operation;
      /** Prefix operation to use instead where no operand precedes (− as negation). */
      prefixAlternative?: Operation | undefined;
    }
  | { type: 'openParen' }
  | { type: 'closeParen' }
  | { type: 'backspace' }
  | { type: 'clear' }
  | { type: 'evaluateStarted' }
  | { type: 'evaluateSucceeded'; result: string }
  | { type: 'evaluateFailed'; message: string; span: Span | null };

export const initialState: CalculatorState = {
  tokens: [],
  status: 'editing',
  result: null,
  error: null,
};

/** Whether "=" would send anything. */
export function canEvaluate(state: CalculatorState): boolean {
  return state.tokens.length > 0 && (state.status === 'editing' || state.status === 'error');
}

export function calculatorReducer(
  state: CalculatorState,
  action: CalculatorAction,
): CalculatorState {
  switch (action.type) {
    case 'clear':
      return initialState;
    case 'evaluateStarted':
      if (!canEvaluate(state)) return state;
      return { ...state, status: 'evaluating', error: null };
    case 'evaluateSucceeded':
      // Only now are the tokens rewritten as evaluated: after a failure they
      // stay as typed, so the user can carry on from there.
      if (state.status !== 'evaluating') return state;
      return {
        ...state,
        tokens: trimDecimalPoints(closeParens(state.tokens)),
        status: 'result',
        result: action.result,
      };
    case 'evaluateFailed':
      if (state.status !== 'evaluating') return state;
      return { ...state, status: 'error', error: { message: action.message, span: action.span } };
    case 'backspace':
      return backspace(state);
    default:
      return input(state, action);
  }
}

type InputAction = Extract<
  CalculatorAction,
  { type: 'digit' | 'decimalPoint' | 'operation' | 'openParen' | 'closeParen' }
>;

/** Applies a key press that edits the expression. */
function input(state: CalculatorState, action: InputAction): CalculatorState {
  if (state.status === 'evaluating') return state;

  let tokens = state.tokens;
  if (state.status === 'result') {
    // After a result, an operator continues from the exact result; anything
    // else starts a new expression.
    tokens =
      continuesResult(action) && state.result !== null
        ? [{ type: 'number', text: state.result, fromResult: true }]
        : [];
  }

  const next = edit(tokens, action);
  if (next === null) return state;
  return { tokens: next, status: 'editing', result: null, error: null };
}

function continuesResult(action: InputAction): boolean {
  return (
    action.type === 'operation' &&
    (action.operation.kind === 'infix' || action.operation.kind === 'postfix')
  );
}

/** What the last token allows next. */
type Position =
  | 'start' // nothing typed yet
  | 'afterOpen' // after "("
  | 'needsOperand' // after an infix or prefix operator
  | 'needsParen' // after a function name whose "(" was deleted
  | 'typingNumber' // inside a number the user is typing
  | 'afterOperand'; // after a complete operand: ")", a result, a constant

function position(tokens: readonly Token[]): Position {
  const last = tokens.at(-1);
  if (last === undefined) return 'start';
  switch (last.type) {
    case 'open':
      return 'afterOpen';
    case 'close':
      return 'afterOperand';
    case 'number':
      return last.fromResult ? 'afterOperand' : 'typingNumber';
    case 'operation':
      switch (last.operation.kind) {
        case 'infix':
        case 'prefix':
          return 'needsOperand';
        case 'function':
          return 'needsParen';
        case 'postfix':
        case 'constant':
          return 'afterOperand';
      }
  }
}

function expectsOperand(pos: Position): boolean {
  return pos === 'start' || pos === 'afterOpen' || pos === 'needsOperand';
}

function endsOperand(pos: Position): boolean {
  return pos === 'typingNumber' || pos === 'afterOperand';
}

/** Returns the new tokens, or null when the key does nothing here. */
function edit(tokens: Token[], action: InputAction): Token[] | null {
  const pos = position(tokens);
  const last = tokens.at(-1);

  switch (action.type) {
    case 'digit': {
      if (last?.type === 'number' && pos === 'typingNumber') {
        const text = last.text === '0' ? action.digit : last.text + action.digit;
        return [...tokens.slice(0, -1), { ...last, text }];
      }
      if (!expectsOperand(pos)) return null;
      return [...tokens, { type: 'number', text: action.digit, fromResult: false }];
    }

    case 'decimalPoint': {
      if (last?.type === 'number' && pos === 'typingNumber') {
        if (last.text.includes('.')) return null;
        return [...tokens.slice(0, -1), { ...last, text: `${last.text}.` }];
      }
      if (!expectsOperand(pos)) return null;
      return [...tokens, { type: 'number', text: '0.', fromResult: false }];
    }

    case 'openParen':
      if (!expectsOperand(pos) && pos !== 'needsParen') return null;
      return [...tokens, { type: 'open' }];

    case 'closeParen':
      if (!endsOperand(pos) || openParens(tokens) <= 0) return null;
      return [...tokens, { type: 'close' }];

    case 'operation':
      return editOperation(tokens, pos, action.operation, action.prefixAlternative);
  }
}

function editOperation(
  tokens: Token[],
  pos: Position,
  operation: Operation,
  prefixAlternative: Operation | undefined,
): Token[] | null {
  const push = (...added: Token[]): Token[] => [...tokens, ...added];
  const op = (o: Operation): Token => ({ type: 'operation', operation: o });

  switch (operation.kind) {
    case 'infix': {
      if (endsOperand(pos)) return push(op(operation));
      const last = tokens.at(-1);
      const lastIsInfix = last?.type === 'operation' && last.operation.kind === 'infix';
      // "−" where an operand is expected negates it: "−3", "2 × −3", "(−1".
      if (prefixAlternative && (pos === 'start' || pos === 'afterOpen' || lastIsInfix)) {
        return push(op(prefixAlternative));
      }
      // Two operators in a row: the second replaces the first.
      if (lastIsInfix) return [...tokens.slice(0, -1), op(operation)];
      // "2 × −" then "+": the new operator replaces the operator and the negation.
      const beforeLast = tokens.at(-2);
      const negatedInfix =
        last?.type === 'operation' &&
        last.operation.kind === 'prefix' &&
        beforeLast?.type === 'operation' &&
        beforeLast.operation.kind === 'infix';
      if (!prefixAlternative && negatedInfix) return [...tokens.slice(0, -2), op(operation)];
      return null;
    }
    case 'postfix':
      return endsOperand(pos) ? push(op(operation)) : null;
    case 'prefix':
    case 'constant':
      return expectsOperand(pos) ? push(op(operation)) : null;
    case 'function':
      return expectsOperand(pos) ? push(op(operation), { type: 'open' }) : null;
  }
}

function backspace(state: CalculatorState): CalculatorState {
  switch (state.status) {
    case 'evaluating':
      return state;
    case 'result':
      return initialState;
    default: {
      const last = state.tokens.at(-1);
      if (last === undefined) return state;
      const shortened =
        last.type === 'number' && !last.fromResult && last.text.length > 1
          ? [...state.tokens.slice(0, -1), { ...last, text: last.text.slice(0, -1) }]
          : state.tokens.slice(0, -1);
      return { ...state, tokens: shortened, status: 'editing', error: null };
    }
  }
}
