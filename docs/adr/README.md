# Architecture Decision Records

Each significant design decision is recorded here as a short ADR
(context → decision → consequences). ADRs are never rewritten once
accepted; a later ADR that changes a decision marks the earlier one as
"Superseded by ADR-NNNN".

| ADR | Title | Status |
|-----|-------|--------|
| [0001](0001-arbitrary-precision-decimal-arithmetic.md) | Arbitrary-precision decimal arithmetic | Accepted |
| [0002](0002-openapi-contract-with-code-generation.md) | OpenAPI contract with code generation | Accepted |
| [0003](0003-single-evaluate-endpoint.md) | A single expression-evaluation endpoint, no per-operation endpoints | Accepted |
| [0004](0004-expressions-sent-as-strings.md) | Expressions are sent to the API as strings | Accepted |
| [0005](0005-fixed-keypad-layout-with-api-metadata.md) | Fixed keypad layout fed by operation metadata from the API | Accepted |
| [0006](0006-single-public-origin-behind-nginx.md) | Single public origin behind nginx | Accepted |
| [0007](0007-repository-layout.md) | Repository layout — services/, web/ and api/ | Accepted |
| [0008](0008-first-version-operation-scope.md) | First version supports only + − × ÷ and parentheses | Superseded by [0013](0013-exponent-square-root-and-percent.md) |
| [0009](0009-stateless-service-no-history.md) | Stateless calculator service, no history | Accepted |
| [0010](0010-taskfile-as-task-runner.md) | Task (Taskfile) as the task runner | Accepted |
| [0011](0011-numeric-semantics.md) | Numeric semantics: precision, rounding, result format and number syntax | Accepted |
| [0012](0012-result-display-format.md) | Result display: 12 digits, scientific notation beyond, exact value kept | Accepted |
| [0013](0013-exponent-square-root-and-percent.md) | Exponentiation, square root and percent | Accepted; percent rule superseded by [0014](0014-percent-of-the-left-operand.md) |
| [0014](0014-percent-of-the-left-operand.md) | Percent after + or − is a percentage of the left operand | Accepted |

## Template

```markdown
# ADR-NNNN: Title

- Status: Proposed | Accepted | Superseded by ADR-NNNN
- Date: YYYY-MM-DD

## Context
## Decision
## Consequences
```
