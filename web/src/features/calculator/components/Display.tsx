import type { DisplayModel } from '../state/display';
import styles from './Display.module.css';

interface DisplayProps {
  model: DisplayModel;
  busy: boolean;
}

/** The calculator screen: expression line above, main line below. */
export function Display({ model, busy }: DisplayProps) {
  return (
    <div className={styles.display} aria-busy={busy}>
      <p className={styles.expression} data-testid="display-expression">
        {model.expression.map((token, index) =>
          token.highlighted ? (
            <mark key={index} className={styles.highlight}>
              {token.label}
            </mark>
          ) : (
            <span key={index}>{token.label}</span>
          ),
        )}
      </p>
      <output
        className={styles.main}
        data-tone={model.tone}
        aria-live="polite"
        title={model.exact ?? undefined}
        data-testid="display-main"
      >
        {model.main}
      </output>
    </div>
  );
}
