import { useCallback, useEffect, useReducer, useRef } from 'react';
import { evaluateExpression } from '../../../api/calculator';
import type { ResolvedKey } from '../layout/keypad';
import {
  calculatorReducer,
  canEvaluate,
  initialState,
  type CalculatorState,
} from '../state/reducer';
import { closeParens, toExpression } from '../state/tokens';

/**
 * Wires the keypad state machine to the API: key presses go to the reducer,
 * "=" sends the expression and reports the outcome back.
 */
export function useCalculator(): { state: CalculatorState; press: (key: ResolvedKey) => void } {
  const [state, dispatch] = useReducer(calculatorReducer, initialState);
  const pending = useRef<AbortController | null>(null);

  useEffect(() => () => pending.current?.abort(), []);

  const evaluate = useCallback((current: CalculatorState) => {
    // A second "=" before the first answer (or before React re-renders)
    // must not send the expression again.
    if (!canEvaluate(current) || pending.current !== null) return;
    const expression = toExpression(closeParens(current.tokens)).text;
    dispatch({ type: 'evaluateStarted' });

    const controller = new AbortController();
    pending.current = controller;
    evaluateExpression(expression, controller.signal)
      .then((outcome) => {
        dispatch(
          outcome.ok
            ? { type: 'evaluateSucceeded', result: outcome.result }
            : { type: 'evaluateFailed', message: outcome.message, span: outcome.span },
        );
      })
      .catch(() => {
        // Aborted by "clear" or unmount: the state has already moved on.
      })
      .finally(() => {
        if (pending.current === controller) pending.current = null;
      });
  }, []);

  const press = useCallback(
    (key: ResolvedKey) => {
      switch (key.kind) {
        case 'digit':
          return dispatch({ type: 'digit', digit: key.digit });
        case 'decimalPoint':
          return dispatch({ type: 'decimalPoint' });
        case 'openParen':
          return dispatch({ type: 'openParen' });
        case 'closeParen':
          return dispatch({ type: 'closeParen' });
        case 'backspace':
          return dispatch({ type: 'backspace' });
        case 'clear':
          pending.current?.abort();
          pending.current = null;
          return dispatch({ type: 'clear' });
        case 'evaluate':
          return evaluate(state);
        case 'blank':
          return;
        case 'operation':
          if (key.operation === null) return;
          return dispatch({
            type: 'operation',
            operation: key.operation,
            prefixAlternative: key.prefixAlternative ?? undefined,
          });
      }
    },
    [evaluate, state],
  );

  return { state, press };
}
