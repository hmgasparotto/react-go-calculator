# ADR-0002: OpenAPI contract with code generation

- Status: Accepted
- Date: 2026-12-07

## Context

The React frontend and the Go service live in the same repository but are
built, tested and deployed independently. Without a shared contract, their
request/response types drift apart silently.

## Decision

`api/openapi.yaml` is the single source of truth for the HTTP API.

- Go server types and interfaces are generated with `oapi-codegen`.
- The TypeScript client/types are generated (`openapi-typescript` or
  `orval`; final choice when the frontend is scaffolded).
- Errors use RFC 9457 Problem Details (`application/problem+json`).
- CI regenerates the code and fails if the committed output differs.

## Consequences

- A contract change is a single, reviewable diff that touches both sides.
- Frontend tests can mock the API from the contract (e.g. MSW).
- The API stays plain REST/JSON, inspectable with curl and browser tools.
- Generated code is committed and must not be edited by hand.
