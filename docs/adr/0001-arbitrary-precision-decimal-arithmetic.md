# ADR-0001: Arbitrary-precision decimal arithmetic

- Status: Accepted
- Date: 2026-12-07

## Context

Binary floating point (`float64`) cannot represent most decimal fractions
exactly, so `0.1 + 0.2` yields `0.30000000000000004`. A calculator is
expected to behave like decimal arithmetic on paper.

## Decision

The calculator service computes with an arbitrary-precision decimal
library (candidate: `github.com/cockroachdb/apd`, which also provides
`Sqrt`, `Ln`, `Exp` and `Pow`). Numbers cross the API as **strings**, never
as JSON numbers, so JavaScript's `number` type never truncates them.

## Consequences

- Results such as `0.1 + 0.2 = 0.3` are exact.
- Precision (significant digits) and rounding mode are explicit,
  configurable settings of the service.
- Operations the library does not provide (e.g. trigonometry) need their
  own implementation (series expansion) or a documented `float64` fallback
  with reduced precision.
- The frontend treats results as opaque strings for display; it does no
  arithmetic of its own.
