import { useServiceHealth, type ServiceHealth } from '../hooks/useServiceHealth';
import styles from './CalculatorPlaceholder.module.css';

const statusText: Record<ServiceHealth, string> = {
  checking: 'Checking service…',
  ok: 'Service connected',
  unavailable: 'Service unavailable',
};

/**
 * Temporary screen shown until the keypad is implemented. It proves the
 * full path: React → generated client → /api proxy → Go service.
 */
export function CalculatorPlaceholder() {
  const health = useServiceHealth();

  return (
    <section className={styles.card} aria-labelledby="calculator-title">
      <h1 id="calculator-title" className={styles.title}>
        Calculator
      </h1>
      <p className={styles.subtitle}>The keypad is coming soon.</p>
      <p role="status" className={styles.status} data-health={health}>
        <span className={styles.dot} aria-hidden="true" />
        {statusText[health]}
      </p>
    </section>
  );
}
