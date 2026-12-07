# ADR-0007: Repository layout — services/, web/ and api/

- Status: Accepted
- Date: 2026-12-07

## Context

The repository holds a React frontend and a Go microservice, built, tested
and deployed independently, sharing an API contract (ADR-0002). The layout
should make that independence visible and leave room for more services.

## Decision

A polyglot monorepo with independent apps side by side:

```
react-go-calculator/
├── api/
│   └── openapi.yaml            # the contract (ADR-0002)
├── services/
│   └── calculator/             # Go module
│       ├── cmd/calculator/     # main: wiring only
│       ├── internal/calculator # domain: lexer, parser, evaluator, registry
│       ├── internal/httpapi    # HTTP adapter: handlers, middleware, errors
│       ├── go.mod
│       └── Dockerfile
├── web/                        # Vite + React + TypeScript
│   ├── src/
│   ├── package.json
│   └── Dockerfile              # nginx image (ADR-0006)
├── docs/adr/
├── .github/workflows/
└── compose.yaml                # plus the root task-runner file
```

Rules:

- Each app owns its own dependencies, build, tests and Dockerfile. No app
  imports code from another app's folders; they share only `api/`.
- Additional Go services go in `services/<name>/`, joined by a root
  `go.work` once there is more than one Go module.
- CI workflows use path filters: changes in `web/` run the frontend
  pipeline, changes in `services/calculator/` run the Go pipeline, and
  changes in `api/` run both plus the generated-code check.

## Consequences

- The structure communicates a multi-service system and scales to more
  services without renaming.
- Root-level tooling (task runner, compose, CI) is the only place that
  knows about all apps.
- Splitting an app into its own repository later is a folder move plus
  publishing `api/` as a shared artifact.
