# react-go-calculator

A full-stack calculator: a **React** frontend talks to a **Go** microservice
through an **OpenAPI** contract. The browser sends an expression such as
`2 + 3 * (4 - 1)`; the Go service parses and evaluates it with
arbitrary-precision decimals and returns the result as a string.

```
browser ──► :8080 nginx ─┬─ /         → React app (static build)
                         └─ /api/...  → Go calculator service (internal only)
```

## Repository layout

| Path | What |
|---|---|
| [`api/openapi.yaml`](api/openapi.yaml) | The API contract; Go and TypeScript code are generated from it |
| [`services/calculator/`](services/calculator) | Go service that parses and evaluates expressions |
| [`web/`](web) | React + TypeScript app, served by nginx in production |
| [`docs/adr/`](docs/adr/README.md) | Architecture Decision Records |
| [`AGENTS.md`](AGENTS.md) | Working agreement for contributors and AI agents |
| `Taskfile.yml`, `compose.yaml` | Root commands and the Docker Compose stack |

## Prerequisites

| Tool | Version | Used for |
|---|---|---|
| [Go](https://go.dev/dl/) | as in [`services/calculator/go.mod`](services/calculator/go.mod) | The calculator service |
| [Node.js](https://nodejs.org/) | 24 or newer | The web app |
| [Task](https://taskfile.dev/installation/) | 3.x | Every project command |
| [Docker](https://docs.docker.com/get-docker/) | with Compose v2 | Running the full stack (optional for development) |

Install Go and Task:

- **Windows:** `winget install GoLang.Go` and `winget install Task.Task`
- **macOS:** `brew install go go-task`
- **Linux:** Go from [go.dev/dl](https://go.dev/dl/); Task with
  `go install github.com/go-task/task/v3/cmd/task@latest` (make sure
  `$(go env GOPATH)/bin` is on your `PATH`)

After installing, **open a new terminal** (or restart your editor) so the
updated `PATH` is picked up, then check:

```sh
go version
node --version
task --version
```

The other Go tools (`oapi-codegen`, `staticcheck`) are pinned in `go.mod`
and run through `go tool`; nothing else needs a global install.

## Setup

Install the [prerequisites](#prerequisites) first: `task setup` uses Go and
Node.js, it does not install them. Then, from the repository root:

```sh
task setup
```

This downloads the Go modules and installs the npm dependencies from the
lockfile.

## Running

### Development (hot reload)

```sh
task dev
```

- Web app: <http://localhost:5173>
- Go service: <http://localhost:8080> (e.g. <http://localhost:8080/healthz>)

The web dev server forwards `/api/*` to the Go service, stripping the
`/api` prefix exactly like nginx does in production, so the app always calls
relative `/api/...` URLs. Stop with `Ctrl+C`.

You can also run each side alone: `task calculator:dev` or `task web:dev`.
To point the dev server at another backend, set `API_TARGET`
(default `http://localhost:8080`).

### Full stack in Docker

```sh
task up
```

- App: <http://localhost:8080> — the page shows the calculator with its keypad enabled
- Go service directly (development override only):
  <http://localhost:8081/healthz>

Stop it with `task down`.

Only nginx is published in [`compose.yaml`](compose.yaml); the calculator
service is reachable on the internal network only. The local
[`compose.override.yaml`](compose.override.yaml) additionally publishes it on
`:8081` for debugging and is never meant for production.

### Configuration

The Go service is configured through environment variables:

| Variable | Default | Meaning |
|---|---|---|
| `PORT` | `8080` | HTTP port |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `REQUEST_TIMEOUT` | `5s` | Maximum time to handle one request |
| `SHUTDOWN_TIMEOUT` | `10s` | Maximum time for graceful shutdown |
| `MAX_REQUEST_BYTES` | `65536` | Maximum request body size |
| `PRECISION` | `34` | Significant digits of results (rounded half to even) |
| `MAX_EXPRESSION_LENGTH` | `1000` | Maximum expression length, in characters |
| `MAX_NESTING_DEPTH` | `100` | Maximum nesting depth. The expression is level 1; each parenthesis, prefix operator and right-hand operand adds a level, and a function call such as `sqrt(` adds two. The default allows 99 nested parentheses |

The web container (nginx) is configured through environment variables:

| Variable | Default | Meaning |
|---|---|---|
| `CALCULATOR_UPSTREAM` | `http://calculator:8080` | Internal address nginx forwards `/api/` to |
| `API_RATE_LIMIT` | `10r/s` | Sustained `/api/` request rate per client address (nginx `rate`, e.g. `10r/s` or `600r/m`) |
| `API_RATE_BURST` | `20` | Extra requests a client may make at once above the rate before getting `429` |

Requests over the limit get `429 Too Many Requests` with an
`application/problem+json` body whose `code` is `rate_limited`. Static files
are not rate limited.

## API usage

With the stack running (`task up`), evaluate an expression:

```sh
curl -s http://localhost:8080/api/v1/evaluate \
  -H 'Content-Type: application/json' \
  -d '{"expression": "0.1 + 0.2"}'
```

```json
{"result":"0.3"}
```

The result is an exact decimal sent as a string, never a JSON number. In
PowerShell, use
`Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/evaluate -ContentType application/json -Body '{"expression": "0.1 + 0.2"}'`.
Errors come back as `application/problem+json` with a `code` and, for
expression errors, the `position` of the offending part. All endpoints and
error codes are described in [`api/openapi.yaml`](api/openapi.yaml).

## Commands

Run `task --list` for the full list. The main ones:

| Command | Does |
|---|---|
| `task setup` | Install dependencies for both apps |
| `task gen` | Regenerate Go and TypeScript code from `api/openapi.yaml` |
| `task dev` | Run the Go service and the web dev server |
| `task test` | Run all unit tests |
| `task lint` | Run linters, format checks and type checks |
| `task build` | Build both apps |
| `task up` / `task down` | Start / stop the Docker Compose stack |

Per-app commands are namespaced, e.g. `task calculator:test`,
`task web:lint`, `task calculator:test -- -race`.

## Changing the API

The contract comes first:

1. Edit [`api/openapi.yaml`](api/openapi.yaml).
2. Run `task gen`.
3. Implement the server side, then the client side.
4. Commit the contract together with the generated files.

Generated files (`*.gen.go`, `*.gen.ts`) are never edited by hand; CI fails
if they are out of date.

## Design decisions

Every significant decision is recorded as an Architecture Decision Record in
[`docs/adr/`](docs/adr/README.md), with its context, the decision and its
consequences. Read the relevant ADRs before changing the area they cover; a
decision is changed by adding a new ADR that supersedes the old one.

## Contributing

Read [`AGENTS.md`](AGENTS.md) before making changes. It describes the folder
structure, dependency rules, testing requirements and scope guardrails that
apply to humans and AI agents alike. In short: follow the ADRs, keep changes
small, run `task lint` and `task test`, and use
[Conventional Commits](https://www.conventionalcommits.org).
