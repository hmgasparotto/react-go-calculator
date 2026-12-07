# ADR-0004: Expressions are sent to the API as strings

- Status: Accepted
- Date: 2026-12-07

## Context

The evaluate endpoint (ADR-0003) could accept either an expression string
(`"2 + 3 * sqrt(4)"`) or a structured token list / syntax tree in JSON.
A structured request avoids server-side parsing but makes the API heavier
and rules out typed or pasted input and simple curl usage.

## Decision

`POST /v1/evaluate` accepts the expression as a **string** in canonical
syntax, built from the `symbol` of each operation published by
`GET /v1/operations` (e.g. `sqrt(`, `^`, `!`, `pi`).

The frontend keeps the expression internally as a list of tokens and
derives two renderings from it:

- **canonical** — sent to the API, e.g. `2 + 3 * sqrt(4)`;
- **display** — shown on screen using operation labels, e.g. `2 + 3 × √(4)`.

## Consequences

- Parsing is the backend's responsibility; the frontend never evaluates.
- Users can type or paste expressions; the registry may accept aliases
  (e.g. `√` for `sqrt`) for typed input.
- The token list lets the UI delete a whole token (`sqrt(`) with one
  backspace.
- The canonical grammar becomes part of the API contract and must be
  documented and versioned with it.
