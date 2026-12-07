# ADR-0008: First version supports only + − × ÷ and parentheses

- Status: Superseded by ADR-0013
- Date: 2026-12-07

## Context

The goal includes advanced operations (powers, roots, logarithms,
trigonometry…). The architecture (ADR-0003) makes each operation a single
registered unit, so the first version can be small without limiting the
future.

## Decision

Version 1 supports:

- the binary operators `+`, `-`, `*`, `/` with standard precedence
  (`*` and `/` bind tighter than `+` and `-`) and left associativity;
- unary minus (e.g. `-3`, `2 * -(1 + 1)`);
- parentheses for grouping;
- decimal number literals.

No functions, constants, postfix operators or advanced operations yet.

## Consequences

- The parser is still built to support every operation kind published by
  `GET /v1/operations` (infix, prefix, postfix, function, constant), so
  advanced operations are added as registry entries, not parser rewrites.
  The grammar is tested with the v1 operations plus test-only fixtures.
- Division by zero is a domain error (RFC 9457 problem details) with the
  position of the offending `/`.
- Divisions that do not terminate (e.g. `1 / 3`) are rounded to the
  service's configured precision and rounding mode (ADR-0001), which are
  documented in the API.
- The keypad layout (ADR-0005) covers digits, the decimal point, the four
  operators, parentheses, clear, backspace and equals.
- Each advanced operation added later is a small, independently reviewable
  change.
