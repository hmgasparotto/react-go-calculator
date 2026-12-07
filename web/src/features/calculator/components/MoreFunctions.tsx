import type { Operation } from '../../../api/client';
import keypadStyles from './Keypad.module.css';
import styles from './MoreFunctions.module.css';

interface MoreFunctionsProps {
  operations: Operation[];
  busy: boolean;
  onPress: (operation: Operation) => void;
}

/**
 * Operations the API supports that the fixed layout does not place
 * (ADR-0005), so new backend operations are usable without a frontend
 * release.
 */
export function MoreFunctions({ operations, busy, onPress }: MoreFunctionsProps) {
  if (operations.length === 0) return null;
  return (
    <details className={styles.panel}>
      <summary className={styles.summary}>More functions</summary>
      <div className={styles.grid} role="group" aria-label="More functions">
        {operations.map((operation) => (
          <button
            key={operation.id}
            type="button"
            className={keypadStyles.key}
            data-kind="operation"
            disabled={busy}
            onClick={() => onPress(operation)}
          >
            {operation.label}
          </button>
        ))}
      </div>
    </details>
  );
}
