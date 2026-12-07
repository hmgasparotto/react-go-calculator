import type { ResolvedKey } from '../layout/keypad';
import styles from './Keypad.module.css';

interface KeypadProps {
  rows: ResolvedKey[][];
  /** Whether operation metadata has loaded (until then every key is disabled). */
  operationsLoaded: boolean;
  busy: boolean;
  onPress: (key: ResolvedKey) => void;
}

/** The fixed keypad grid (ADR-0005). */
export function Keypad({ rows, operationsLoaded, busy, onPress }: KeypadProps) {
  return (
    <div className={styles.keypad} role="group" aria-label="Keypad">
      {rows.flatMap((row, r) =>
        row.map((key, c) => {
          const id = `${r}-${c}`;
          if (key.kind === 'blank') return <span key={id} aria-hidden="true" />;
          if (key.kind === 'operation' && key.operation === null) {
            // Loaded but unknown to the API: leave the slot empty.
            if (operationsLoaded) return <span key={id} aria-hidden="true" />;
            return (
              <button key={id} type="button" className={styles.key} data-kind="operation" disabled>
                …
              </button>
            );
          }
          const { label, name } = describe(key);
          return (
            <button
              key={id}
              type="button"
              className={styles.key}
              data-kind={key.kind}
              aria-label={name}
              disabled={!operationsLoaded || (busy && key.kind !== 'clear')}
              onClick={() => onPress(key)}
            >
              {label}
            </button>
          );
        }),
      )}
    </div>
  );
}

/** Visible label and accessible name of a key. */
function describe(key: Exclude<ResolvedKey, { kind: 'blank' }>): {
  label: string;
  name: string | undefined;
} {
  switch (key.kind) {
    case 'digit':
      return { label: key.digit, name: undefined };
    case 'decimalPoint':
      return { label: '.', name: 'Decimal point' };
    case 'openParen':
      return { label: '(', name: 'Open parenthesis' };
    case 'closeParen':
      return { label: ')', name: 'Close parenthesis' };
    case 'clear':
      return { label: 'AC', name: 'Clear' };
    case 'backspace':
      return { label: '⌫', name: 'Delete' };
    case 'evaluate':
      return { label: '=', name: 'Equals' };
    case 'operation':
      return { label: key.operation?.label ?? '', name: undefined };
  }
}
