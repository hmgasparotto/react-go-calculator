# ADR-0010: Task (Taskfile) as the task runner

- Status: Accepted
- Date: 2026-12-07

## Context

The repository needs one command interface for development, testing,
linting, code generation and builds, across a Go service and a React app
(ADR-0007). Developers may use Windows, macOS or Linux, and CI runs on
Linux. `make` is not available by default on Windows. Alternatives
considered: root npm scripts, `just`, Make.

## Decision

Use [Task](https://taskfile.dev) with YAML Taskfiles:

- a root `Taskfile.yml` that includes per-app Taskfiles
  (`services/calculator/Taskfile.yml`, `web/Taskfile.yml`) under
  namespaces such as `calculator:` and `web:`;
- each app owns its own tasks; the root composes them (e.g. `task test`
  runs `calculator:test` and `web:test` in parallel);
- code generation declares `sources`/`generates` so it reruns only when
  `api/openapi.yaml` (or the generator config) changes;
- every public task has a `desc`, so `task --list` documents the commands.

## Consequences

- The same commands work on Windows, macOS, Linux and in CI.
- Task is an extra tool to install (`winget install Task.Task`,
  `brew install go-task`, `go install`, or the npm package); the README
  documents this, and CI installs it in a setup step.
- Fewer contributors know Task than Make; the YAML is self-explanatory and
  `task --list` lowers the learning curve.
- Tasks must avoid OS-specific external commands (e.g. `rm`, `cp`); where
  unavoidable, use Task's platform-specific tasks or Go/Node tooling.
