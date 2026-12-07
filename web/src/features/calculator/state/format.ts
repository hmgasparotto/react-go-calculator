/**
 * Shortens a decimal result string for the display (ADR-0012): 12 digit
 * slots, plain notation for 1e-6 ≤ |x| < 1e12, scientific notation beyond,
 * rounded half to even.
 *
 * This is string manipulation on the digits; the value is never converted
 * to a JavaScript number (ADR-0001). Input that is not a decimal string is
 * returned unchanged.
 */
export const DISPLAY_DIGITS = 12;
const MIN_PLAIN_EXPONENT = -6;

const DECIMAL = /^([+-]?)(\d*)(?:\.(\d*))?(?:[eE]([+-]?\d+))?$/;

export function formatForDisplay(value: string): string {
  const match = DECIMAL.exec(value);
  if (!match) return value;
  const [, sign = '', intPart = '', fracPart = '', exponentPart = '0'] = match;
  if (intPart === '' && fracPart === '') return value;

  const all = intPart + fracPart;
  const first = all.search(/[1-9]/);
  if (first === -1) return '0';

  // Significant digits, and the decimal exponent of the first one
  // (123.4 → digits "1234", exponent 2).
  const digits = all.slice(first);
  let exponent = intPart.length - 1 - first + Number.parseInt(exponentPart, 10);

  let rounded = roundDigits(digits, significantDigits(exponent));
  if (rounded.carried) {
    exponent += 1;
    // A carry can move the value out of the plain range (999999999999.5 →
    // 1e12); rounding "1" again for the new range changes nothing.
    rounded = roundDigits(rounded.digits, significantDigits(exponent));
  }

  const negative = sign === '-' ? '-' : '';
  return (
    negative +
    (isPlain(exponent) ? plain(rounded.digits, exponent) : scientific(rounded.digits, exponent))
  );
}

function isPlain(exponent: number): boolean {
  return exponent >= MIN_PLAIN_EXPONENT && exponent < DISPLAY_DIGITS;
}

/** How many significant digits fit the display for a value of exponent. */
function significantDigits(exponent: number): number {
  if (!isPlain(exponent) || exponent >= 0) return DISPLAY_DIGITS;
  // Below 1 the leading "0" and the zeros after the point use slots too.
  return DISPLAY_DIGITS + exponent;
}

/**
 * Rounds a string of significant digits to at most n digits, half to even,
 * and drops trailing zeros. carried is true when rounding up added a digit
 * (999 → 1000), i.e. the exponent grows by one.
 */
export function roundDigits(digits: string, n: number): { digits: string; carried: boolean } {
  if (digits.length <= n) return { digits: trimZeros(digits), carried: false };

  const kept = digits.slice(0, n);
  const rest = digits.slice(n);
  const firstDropped = rest.charAt(0);
  const last = kept.charAt(kept.length - 1);
  const roundUp =
    firstDropped > '5' ||
    (firstDropped === '5' && (/[1-9]/.test(rest.slice(1)) || '13579'.includes(last)));
  if (!roundUp) return { digits: trimZeros(kept), carried: false };

  const incremented = increment(kept);
  if (incremented.length > kept.length) {
    return { digits: trimZeros(incremented.slice(0, n)), carried: true };
  }
  return { digits: trimZeros(incremented), carried: false };
}

/** Adds one to a string of decimal digits ("199" → "200", "99" → "100"). */
function increment(digits: string): string {
  const out = digits.split('');
  for (let i = out.length - 1; i >= 0; i -= 1) {
    if (out[i] !== '9') {
      out[i] = String.fromCharCode((out[i] ?? '0').charCodeAt(0) + 1);
      return out.join('');
    }
    out[i] = '0';
  }
  return `1${out.join('')}`;
}

function trimZeros(digits: string): string {
  const trimmed = digits.replace(/0+$/, '');
  return trimmed === '' ? '0' : trimmed;
}

function plain(digits: string, exponent: number): string {
  if (exponent < 0) return `0.${'0'.repeat(-exponent - 1)}${digits}`;
  const integer = digits.slice(0, exponent + 1).padEnd(exponent + 1, '0');
  const fraction = digits.slice(exponent + 1);
  return fraction === '' ? integer : `${integer}.${fraction}`;
}

function scientific(digits: string, exponent: number): string {
  const mantissa = digits.length > 1 ? `${digits.charAt(0)}.${digits.slice(1)}` : digits;
  return `${mantissa}e${exponent}`;
}
