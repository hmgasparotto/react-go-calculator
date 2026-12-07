import { useEffect, useMemo } from 'react';
import { useCalculator } from '../hooks/useCalculator';
import { useKeyboard } from '../hooks/useKeyboard';
import { useOperations } from '../hooks/useOperations';
import { KEYPAD_LAYOUT, resolveKeypad } from '../layout/keypad';
import { displayModel } from '../state/display';
import styles from './Calculator.module.css';
import { Display } from './Display';
import { Keypad } from './Keypad';
import { MoreFunctions } from './MoreFunctions';

/** The calculator: display, keypad and the "more functions" panel. */
export function Calculator() {
  const operations = useOperations();
  const keypad = useMemo(
    () => resolveKeypad(KEYPAD_LAYOUT, operations.operations),
    [operations.operations],
  );
  const { state, press } = useCalculator();
  // Without the operations the operator keys cannot work, and typing only the
  // digits would silently build a different expression: accept no input at all.
  const ready = operations.status === 'ready';
  useKeyboard(keypad, press, ready);

  useEffect(() => {
    if (keypad.missing.length > 0) {
      console.warn('Keypad operations not supported by the API, hidden:', keypad.missing);
    }
  }, [keypad.missing]);

  const busy = state.status === 'evaluating';

  return (
    <section className={styles.card} aria-labelledby="calculator-title">
      <h1 id="calculator-title" className={styles.title}>
        Calculator
      </h1>
      <Display model={displayModel(state)} busy={busy} />
      {operations.status === 'error' && (
        <p role="alert" className={styles.alert}>
          Could not load the operations.{' '}
          <button type="button" className={styles.retry} onClick={operations.retry}>
            Retry
          </button>
        </p>
      )}
      <Keypad rows={keypad.rows} operationsLoaded={ready} busy={busy} onPress={press} />
      <MoreFunctions
        operations={keypad.unplaced}
        busy={busy}
        onPress={(operation) =>
          press({ kind: 'operation', id: operation.id, operation, prefixAlternative: null })
        }
      />
    </section>
  );
}
