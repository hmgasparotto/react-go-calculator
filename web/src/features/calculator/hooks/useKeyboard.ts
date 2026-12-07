import { useEffect, useEffectEvent } from 'react';
import { keyForKeyboard, type ResolvedKey, type ResolvedKeypad } from '../layout/keypad';

/**
 * Lets the physical keyboard press keypad keys while the page has focus.
 * Does nothing while disabled, so the keys keep their usual browser meaning.
 */
export function useKeyboard(
  keypad: ResolvedKeypad,
  press: (key: ResolvedKey) => void,
  enabled: boolean,
): void {
  const onKeyDown = useEffectEvent((event: KeyboardEvent) => {
    if (!enabled || event.ctrlKey || event.metaKey || event.altKey) return;
    // Buttons that are not calculator keys keep Enter for themselves.
    const target = event.target instanceof Element ? event.target : null;
    if (event.key === 'Enter' && target?.closest('[data-native-enter]')) return;
    const key = keyForKeyboard(event.key, keypad);
    if (key === null) return;
    // Also stops Enter from pressing the last clicked button again: Enter
    // otherwise always means "=". Space still presses a focused button.
    event.preventDefault();
    press(key);
  });

  useEffect(() => {
    const listener = (event: KeyboardEvent) => onKeyDown(event);
    window.addEventListener('keydown', listener);
    return () => window.removeEventListener('keydown', listener);
  }, []);
}
