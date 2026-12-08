# ADR-0013: Exponentiation, square root and percent

- Status: Accepted; percent rule superseded by ADR-0014
- Date: 2026-12-07

## Context

ADR-0008 limited version 1 to `+ − × ÷`, unary minus and parentheses. The
original brief asked for advanced arithmetic, and the next operations users
expect on a calculator are powers, square roots and percentages.

ADR-0008 also stated that the parser already supported every operation kind
published by `GET /v1/operations`. It did not: only `infix` and `prefix`
were implemented. Square root and percent need the `function` and `postfix`
kinds.

## Decision

The service supports, in addition to ADR-0008's set:

| id     | kind     | symbol | label | precedence | meaning |
|--------|----------|--------|-------|------------|---------|
| `pow`  | infix    | `^`    | `^`   | 4, right-associative | `a` raised to the power `b` |
| `sqrt` | function (arity 1) | `sqrt` | `√` | — | square root, written `sqrt(x)` |
| `pct`  | postfix  | `%`    | `%`   | 5 | `x / 100` |

- **Precedence.** `pow` binds tighter than unary minus (3), so `-2^2` is
  `-(2^2)` = `-4`, as in mathematical notation; `2^-3` is `0.125`.
  `2^3^2` is `2^(3^2)` = `512`. `pct` binds tightest: `2^50%` is `2^0.5`.
- **Percent is plain division by 100**, wherever it appears:
  `50%` = `0.5`, `200 * 10%` = `20`, `200 + 10%` = `200.1`. The
  handheld-calculator reading (`200 + 10%` = `220`) is not used: it makes
  the meaning of `%` depend on the surrounding operator.
- **Function syntax.** A function is its symbol followed by a parenthesized
  argument: `sqrt(2)`. `sqrt 2` is a parse error.
- **Special cases of `pow`:** `0^0` = `1`; zero to a negative power is
  `division_by_zero`; a negative base with a non-integer exponent
  (`(-8)^0.5`) is `invalid_operand`.
- **Square root** of a negative number is `invalid_operand`.
- **New error code `invalid_operand`** (status 422): an operand is outside
  the operation's domain. Its position is the span of the operation.
- **Precision (ADR-0011).** Every result is rounded to the configured
  precision (34 digits), half to even. Square roots are correctly rounded.
  Integer exponents are computed by repeated multiplication at extended
  precision. Non-integer exponents are computed as `exp(b·ln a)` and may
  differ from the correctly rounded value by one unit in the last digit.
  Percent is exact.
- **Run time.** Before computing a power, the service estimates the
  magnitude of the result from the operands' digit counts and exponents.
  When it clearly exceeds the exponent range, the result is `overflow`
  without computing it, so inputs like `9^9^9` fail immediately.
- **Keypad (ADR-0005).** A new top row places `sqrt`, `pow` and `pct`.

## Consequences

- The parser supports four operation kinds (`infix`, `prefix`, `postfix`,
  `function` with one argument). Constants and multi-argument functions
  still need parser work (an argument separator) and a new ADR.
- The API publishes `arity` for function operations.
- ADR-0008 is superseded by this ADR.
