import { CalculatorPlaceholder } from '../features/calculator/components/CalculatorPlaceholder';
import styles from './App.module.css';

export function App() {
  return (
    <main className={styles.shell}>
      <CalculatorPlaceholder />
    </main>
  );
}
