# AGENTS.md

Instructions for AI coding agents (and humans) working in this repository.
Read this file fully before changing anything. If an instruction here
conflicts with a request, stop and ask instead of guessing.

## 1. What this project is

A calculator: a **React frontend** (`web/`) talks to a **Go microservice**
(`services/calculator/`) through an **OpenAPI contract** (`api/openapi.yaml`).
The browser sends an expression string; the Go service parses and evaluates
it with arbitrary-precision decimals and returns the result as a string.

## 2. Architecture decisions are binding

All design decisions live in [`docs/adr/`](docs/adr/README.md). They are the
source of truth for *why* the code looks the way it does.

- Read the ADRs relevant to your change before writing code.
- **Never implement something that contradicts an accepted ADR.** If a change
  requires it, stop and propose a new ADR that supersedes the old one; do not
  edit accepted ADRs (only their `Status` line, to mark them superseded).
- Decisions most likely to be violated by accident:
  - ADR-0001: no `float64` (or JS `number`) arithmetic on calculator values;
    numbers cross the API as strings.
  - ADR-0003: the public API is only `POST /v1/evaluate`, `GET /v1/operations`
    and health endpoints. No per-operation endpoints.
  - ADR-0004: expressions are sent as strings in canonical syntax.
  - ADR-0005: the keypad is a fixed layout keyed by operation **id**; labels and
    symbols come from the API, never from frontend constants.
  - ADR-0006: the browser calls only relative `/api/...` URLs.
  - ADR-0013 (superseding ADR-0008): the supported operations are `+ - * /`,
    `^`, `sqrt`, `%`, unary minus and parentheses.
  - ADR-0009: the service is stateless. No database, no history, no
    `localStorage` history.

## 3. Repository map and ownership boundaries

```
api/openapi.yaml            The contract. Change it first, then regenerate.
services/calculator/        Go module (independent go.mod, Taskfile, Dockerfile)
  cmd/calculator/           main: configuration and wiring only, no logic
  internal/config/          environment-variable configuration
  internal/calculator/      DOMAIN: pure, no HTTP, no I/O; calculator.go is the facade
    calcerr/                positional error type shared by every stage
    token/ lexer/ ast/      expression syntax
    parser/                 builds the AST; contains no math
    eval/                   walks the AST; contains no math, asks the registry
    ops/                    operation registry; each operation is one file
  internal/httpapi/         HTTP ADAPTER: handlers, middleware, error mapping
    api.gen.go              GENERATED from the contract. Never edit by hand.
web/                        React app (independent package.json, Taskfile, Dockerfile)
  src/app/                  app shell, providers, top-level layout
  src/features/calculator/  the calculator feature
    components/             presentational React components
    state/                  pure state machine (reducer) for keypad/display
    hooks/                  React hooks wiring state and API
    layout/                 fixed keypad layout keyed by operation id
  src/api/                  API access; schema.gen.ts is GENERATED, never edit
  src/shared/               reusable UI primitives and utilities, no feature logic
  src/styles/               design tokens and global styles
  nginx/                    nginx config template for the web container
docs/adr/                   Architecture Decision Records
.github/workflows/          CI, one workflow per app; each also checks its generated code
```

Boundary rules:

- **Apps never import from each other's folders.** They share only `api/`.
- New Go services go in `services/<name>/`; new top-level folders need an ADR.
- Do not create new top-level folders, new packages outside this map, or new
  feature folders without saying why in your summary.

## 4. Go service rules

**Dependency direction** (arrows mean "may import"):

```
cmd/calculator ─► internal/config, internal/httpapi, internal/calculator
internal/httpapi ─► internal/calculator (the facade package only)
internal/calculator ─► its sub-packages
internal/calculator/eval ─► ast, calcerr, ops
internal/calculator/parser ─► token, ast, calcerr, ops (metadata only)
internal/calculator/lexer ─► token, calcerr
internal/calculator/calcerr ─► token
internal/calculator/ops ─► decimal library only
```

- `internal/calculator/**` must not import `net/http`, `internal/httpapi`,
  `internal/config`, loggers, or anything that does I/O.
- The parser and evaluator contain **no arithmetic**. All math lives in
  `ops/`, one operation per file, registered in the registry.
- Use the standard library `net/http` router. No web frameworks.
- Logging: `log/slog`, JSON to stdout, only in adapters and `cmd/`.
- Configuration comes only from environment variables via `internal/config`.
- Errors returned to clients are RFC 9457 problem details
  (`application/problem+json`), mapped in `internal/httpapi` from typed domain
  errors. Parse and domain errors carry the position in the expression.
- Enforce limits (expression length, nesting depth, request timeout) and keep
  them configurable.
- Prefer small interfaces defined by the consumer. No global mutable state
  other than the registry built at startup.

## 5. Frontend rules

- TypeScript strict mode. No `any` without a comment explaining why.
- **The frontend never does calculator arithmetic.** Results are opaque
  strings from the API.
- All HTTP calls go through `src/api/`, using the generated types. No `fetch`
  calls elsewhere, and no hard-coded hosts: base path is `/api`.
- Keypad/display logic lives in `state/` as a pure reducer, tested without
  rendering.
- Styling: CSS Modules plus design tokens in `src/styles/`. No UI frameworks or
  CSS-in-JS libraries without an ADR.
- Components are function components; keep them presentational, move logic to
  hooks or `state/`.

## 6. Contract-first workflow

Any change to the API, in this order:

1. Edit `api/openapi.yaml`.
2. Run `task gen` to regenerate Go and TypeScript code.
3. Implement the server side, then the client side.
4. Commit the contract and the generated files together.

CI fails if generated files are out of date. Never hand-edit `*.gen.go` or
`*.gen.ts`.

## 7. Commands

Run everything through Task from the repository root (`task --list` shows all):

| Command | Does |
|---|---|
| `task gen` | Regenerate code from `api/openapi.yaml` |
| `task dev` | Run the Go service and the Vite dev server |
| `task test` | All unit tests (Go and web) |
| `task lint` | All linters and format checks |
| `task build` | Build both apps |
| `task up` / `task down` | Start / stop the stack with Docker Compose |

Per-app tasks are namespaced: `task calculator:test`, `task web:lint`, etc.
Do not add scripts that bypass Task for anything CI also runs.

## 8. Testing requirements

- Every behaviour change comes with tests in the same change.
- Go: table-driven tests next to the code (`*_test.go`); `httptest` for
  handlers; fuzz tests for the lexer and parser.
- Each operation in `ops/` has its own table test, including error cases
  (e.g. division by zero).
- Web: Vitest + Testing Library, colocated `*.test.ts(x)`; mock the API with
  MSW, never by stubbing `fetch` directly.
- There are no end-to-end browser tests yet. If they are added, keep them to
  critical flows; the test tool is a new dependency (see section 9).
- `task test` and `task lint` must pass before you consider work done.

## 9. Scope guardrails

Do **not**, unless the request explicitly asks for it **and** an ADR covers it:

- add operations beyond ADR-0013's scope;
- add endpoints, persistence, authentication, history, or user accounts;
- add dependencies (Go modules or npm packages). If one is truly needed,
  explain why in your summary and prefer the standard library;
- add frameworks, state-management libraries, or UI kits;
- refactor code unrelated to the task;
- change CI, Docker or nginx configuration as a side effect of another change.

When something is ambiguous, ask. When you notice a problem outside the task,
mention it instead of fixing it.

## 10. Conventions

- Line endings are LF (enforced by `.gitattributes`); formatting by `gofmt`
  and Prettier, configured by `.editorconfig`.
- Commits follow [Conventional Commits](https://www.conventionalcommits.org):
  `feat(calculator): ...`, `fix(web): ...`, `docs(adr): ...`, `chore: ...`.
  Scopes: `calculator`, `web`, `api`, `adr`, `ci`, `infra`.
- One logical change per commit; contract changes include their generated code.
- Branch names: `feat/...`, `fix/...`, `docs/...`, `chore/...`.

## 11. Definition of done

- [ ] Follows the accepted ADRs, or adds a new ADR for a changed decision.
- [ ] Code is in the right folder per section 3 and respects dependency rules.
- [ ] Tests added or updated; `task test` passes.
- [ ] `task lint` passes; generated code is up to date (`task gen` produces no diff).
- [ ] No new dependencies, endpoints or folders without a stated reason.
- [ ] Summary lists what changed, what was not done, and any open questions.
