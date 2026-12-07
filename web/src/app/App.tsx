import { Calculator } from '../features/calculator/components/Calculator';
import styles from './App.module.css';

export function App() {
  return (
    <main className={styles.shell}>
      <Calculator />
    </main>
  );
}
