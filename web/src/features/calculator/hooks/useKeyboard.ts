import { useEffect, useEffectEvent } from 'react';
import { keyForKeyboard, type ResolvedKey, type ResolvedKeypad } from '../layout/keypad';

/** Lets the physical keyboard press keypad keys while the page has focus. */
export function useKeyboard(keypad: ResolvedKeypad, press: (key: ResolvedKey) => void): void {
  const onKeyDown = useEffectEvent((event: KeyboardEvent) => {
    if (event.ctrlKey || event.metaKey || event.altKey) return;
    const key = keyForKeyboard(event.key, keypad);
    if (key === null) return;
    // Also stops Enter from pressing the last clicked button again: Enter
    // always means "=". Space still presses a focused button.
    event.preventDefault();
    press(key);
  });

  useEffect(() => {
    const listener = (event: KeyboardEvent) => onKeyDown(event);
    window.addEventListener('keydown', listener);
    return () => window.removeEventListener('keydown', listener);
  }, []);
}
