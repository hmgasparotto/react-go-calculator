# ADR-0011: Numeric semantics — precision, rounding, result format and number syntax

- Status: Accepted
- Date: 2026-12-07

## Context

ADR-0001 chose arbitrary-precision decimal arithmetic but left the concrete
precision, rounding mode, result format and accepted number syntax open.
These are visible to users and part of the API's behaviour.

## Decision

- **Precision:** 34 significant digits (the IEEE 754 decimal128 precision).
  Configurable through the service configuration; 34 is the default.
- **Rounding:** round half to even ("banker's rounding"), applied to every
  operation result and to number literals longer than the precision.
- **Exponent range:** decimal128 limits. Results beyond the maximum are an
  `overflow` error; results below the minimum underflow towards zero.
- **Result format:** normalized plain decimal: no exponent notation, trailing
  fractional zeros removed (`2.50` → `2.5`, `4.0` → `4`), negative zero shown
  as `0`.
- **Number syntax in expressions:** plain decimals only: `12`, `3.5`, `0.5`
  and `.5`. Not accepted: scientific notation (`1e3`), a trailing decimal
  point (`1.`), digit separators, and implicit multiplication (`2(3)` must be
  written `2*(3)`).

Examples: `2/3` = `0.6666666666666666666666666666666667`,
`0.1 + 0.2` = `0.3`, `1/3*3` = `0.9999999999999999999999999999999999`.

## Consequences

- Results are exact for terminating decimals and deterministic everywhere.
- Very large or very small results produce long strings; the UI decides how
  to shorten them for display.
- Adding scientific notation or implicit multiplication later is a syntax
  extension that needs a new ADR.
