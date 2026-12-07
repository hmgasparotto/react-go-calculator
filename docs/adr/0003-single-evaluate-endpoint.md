# ADR-0003: A single expression-evaluation endpoint, no per-operation endpoints

- Status: Accepted
- Date: 2026-12-07

## Context

Two API styles were considered:

1. One endpoint per operation (`POST /v1/operations/{op}`), with the
   frontend driving the calculation step by step.
2. One endpoint that evaluates a whole expression, with the backend owning
   parsing, precedence and parentheses.

Option 2 keeps all calculator logic in the Go service and supports
scientific-calculator behaviour (precedence, nesting) out of the box.

## Decision

The public API starts with:

- `POST /v1/evaluate` — evaluates an expression and returns the result.
- `GET /v1/operations` — lists supported operations and their metadata
  (id, kind, symbol, label, arity, precedence, associativity, category),
  so the frontend does not hard-code operation names.

Per-operation endpoints are **not** exposed for now.

Internally the service is a pipeline of independently testable packages:
lexer → parser → AST → evaluator → operation registry. Each operation is
its own unit (one file, own table tests) registered in the registry; the
parser and evaluator contain no math and look operations up by symbol.

## Consequences

- Smaller public surface to keep stable and document.
- Adding an operation = one new file + one registration; no change to the
  parser, the API contract or (for non-keypad operations) the frontend.
- The service must guard against abusive input: maximum expression length,
  maximum nesting depth, operation-specific limits (e.g. factorial size)
  and a per-request timeout.
- Parse and domain errors carry the position in the expression so the UI
  can highlight the offending part.
- Per-operation endpoints remain cheap to add later as a thin adapter over
  the same registry, should a client need them (new ADR required).
