import { useEffect, useRef, useState, type CSSProperties } from 'react';
import type { DisplayModel } from '../state/display';
import styles from './Display.module.css';

interface DisplayProps {
  model: DisplayModel;
  busy: boolean;
}

/** The calculator screen: expression line above, main line below. */
export function Display({ model, busy }: DisplayProps) {
  // The exact value the user asked to see; a different result starts rounded.
  const [expanded, setExpanded] = useState<string | null>(null);
  const showExact = model.exact !== null && expanded === model.exact;
  const text = showExact ? (model.exact ?? '') : model.main;

  // Both lines have a maximum height. Keep the part that matters in view: the
  // error's position, or else the end of what is being typed.
  const expressionRef = useRef<HTMLParagraphElement>(null);
  const mainRef = useRef<HTMLOutputElement>(null);
  useEffect(() => {
    const expression = expressionRef.current;
    const main = mainRef.current;
    if (!expression || !main) return;
    const mark = expression.querySelector('mark');
    expression.scrollTop = mark ? mark.offsetTop : expression.scrollHeight;
    main.scrollTop = model.tone === 'normal' ? main.scrollHeight : 0;
  });

  return (
    <div className={styles.display} aria-busy={busy}>
      <p ref={expressionRef} className={styles.expression} data-testid="display-expression">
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
        ref={mainRef}
        className={styles.main}
        data-tone={model.tone}
        // The font shrinks to fit this many characters on one line.
        style={{ '--chars': text.length } as CSSProperties}
        aria-live="polite"
        title={model.exact ?? undefined}
        data-testid="display-main"
      >
        {text}
      </output>
      {model.exact !== null && (
        <button
          type="button"
          className={styles.exactToggle}
          data-native-enter
          onClick={() => setExpanded(showExact ? null : model.exact)}
        >
          {showExact ? 'Show rounded value' : 'Show exact value'}
        </button>
      )}
    </div>
  );
}
