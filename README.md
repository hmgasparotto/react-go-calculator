# react-go-calculator

Full-stack calculator with basic and advanced arithmetic operations: a React
frontend talks to a Go microservice through an OpenAPI contract.

- Architecture decisions: [`docs/adr/`](docs/adr/README.md)
- Working agreement for contributors and AI agents: [`AGENTS.md`](AGENTS.md)

## Layout

| Path | What |
|---|---|
| `api/openapi.yaml` | The API contract (source of truth) |
| `services/calculator/` | Go service that parses and evaluates expressions |
| `web/` | React + TypeScript frontend (Vite), served by nginx in production |
| `docs/adr/` | Architecture Decision Records |

## Prerequisites

- [Go](https://go.dev/dl/) (version in `services/calculator/go.mod`)
- [Node.js](https://nodejs.org/) 24+
- [Task](https://taskfile.dev/installation/) — `winget install Task.Task`, `brew install go-task`
- [Docker](https://docs.docker.com/get-docker/) (for `task up`)

## Getting started

```sh
task setup   # install dependencies
task dev     # Go service on :8080, Vite dev server on http://localhost:5173
task test    # unit tests
task lint    # linters and type checks
task up      # full stack in Docker on http://localhost:8080
```

`task --list` shows every command.
