# ADR-0009: Stateless calculator service, no history

- Status: Accepted
- Date: 2026-12-07

## Context

A calculation history could live nowhere, in the browser, or on the
server. Server-side history requires a database, a storage layer and a
notion of users or sessions, which is significant scope.

## Decision

The calculator service is **stateless**: each request is evaluated on its
own and nothing is stored. The first version has no calculation history,
neither in the browser nor on the server.

## Consequences

- No database, migrations or user/session model.
- The service scales horizontally with no coordination: any replica can
  serve any request, and no sticky routing is needed.
- Tests are pure input/output; no fixtures for stored state.
- History can be added later as its own feature with its own ADR: either
  browser-only (no backend change) or as a separate concern that does not
  turn the evaluation path stateful.
