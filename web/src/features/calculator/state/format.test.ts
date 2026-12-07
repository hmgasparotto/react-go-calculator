import { describe, expect, it } from 'vitest';
import { formatForDisplay, roundDigits } from './format';

describe('formatForDisplay', () => {
  it.each([
    // Short values are shown as they are.
    ['0', '0'],
    ['-0', '0'],
    ['5', '5'],
    ['-12.5', '-12.5'],
    ['0.3', '0.3'],
    // 12 digit slots, rounded half to even.
    ['123456789012', '123456789012'],
    ['123456.789012345', '123456.789012'],
    ['0.6666666666666666666666666666666667', '0.66666666667'],
    ['0.3333333333333333333333333333333333', '0.33333333333'],
    ['-0.6666666666666666666666666666666667', '-0.66666666667'],
    ['0.9999999999999999999999999999999999', '1'],
    ['1.0000000000005', '1'],
    ['1.000000000015', '1.00000000002'],
    // Plain down to 1e-6, scientific below.
    ['0.000001234567890123', '0.00000123457'],
    ['0.0000001', '1e-7'],
    ['0.00000012345678901234567', '1.23456789012e-7'],
    // Scientific from 1e12.
    ['1000000000000', '1e12'],
    ['999999999999.5', '1e12'],
    ['1219326311370217952237463801111264000000', '1.21932631137e39'],
    ['-25000000000000', '-2.5e13'],
    // Exponent input is also understood.
    ['1.5e-7', '1.5e-7'],
    ['12e3', '12000'],
  ])('%s → %s', (input, want) => {
    expect(formatForDisplay(input)).toBe(want);
  });

  it('returns input that is not a decimal unchanged', () => {
    expect(formatForDisplay('NaN')).toBe('NaN');
    expect(formatForDisplay('')).toBe('');
  });
});

describe('roundDigits', () => {
  it.each([
    ['12345', 3, '123', false],
    ['12351', 3, '124', false],
    ['1225', 3, '122', false], // tie, even stays
    ['1235', 3, '124', false], // tie, odd rounds up
    ['12250001', 3, '123', false], // above the tie
    ['9996', 3, '1', true],
    ['1200', 5, '12', false],
  ])('%s to %i digits', (digits, n, want, carried) => {
    expect(roundDigits(digits, n)).toEqual({ digits: want, carried });
  });
});
