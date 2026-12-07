# ADR-0012: Result display — 12 digits, scientific notation beyond, exact value kept

- Status: Accepted
- Date: 2026-12-07

## Context

ADR-0011 returns results with up to 34 significant digits as normalized
plain decimals, and leaves it to the UI to shorten them for display.
`2/3` is `0.6666666666666666666666666666666667`; `10^40`-sized results are
41 characters long. A calculator display has room for far less, and
ADR-0001 forbids the frontend from doing arithmetic with JavaScript
numbers.

## Decision

- **The display has 12 digit slots.** A result is shown in plain notation
  when it fits them, otherwise in scientific notation.
  - Plain when `1e-6 ≤ |x| < 1e12` (or `x` is `0`): rounded to fit the
    12 slots, counting the leading `0` of numbers below 1
    (`2/3` → `0.66666666667`, `123456.789012345` → `123456.789012`).
  - Scientific otherwise: a mantissa of up to 12 significant digits and an
    exponent, written `1.23456789012e15` or `1.5e-7`.
  - Rounding is half to even, as in the service; trailing fractional zeros
    are removed.
- **The shortening is pure string manipulation** on the decimal string
  (digits, sign and decimal point position). It never converts the value to
  a JavaScript `number`, so it cannot lose precision silently.
- **The exact value is kept.** The UI stores the full result string; it is
  available on the display (as its accessible title) and is what a follow-up
  calculation sends to the API (`2/3` then `× 3` sends the 34-digit value,
  not the 12-digit display).

## Consequences

- Display rounding lives in the frontend's pure display logic and is unit
  tested without rendering.
- Users see a rounded value while calculations continue with the exact one,
  as on handheld calculators.
- Changing the number of slots or the plain/scientific thresholds is a
  frontend-only change that does not touch the API.
