# ADR-0014: Percent after + or − is a percentage of the left operand

- Status: Accepted
- Date: 2026-12-08

## Context

ADR-0013 defined postfix `%` as plain division by 100 wherever it appears,
so `200 + 10%` = `200.1`. It rejected the handheld-calculator reading
because it makes the meaning of `%` depend on the surrounding operator.

A usability test showed that users expect `200 + 10% =` to give `220`, as
phone and desk calculators do, and read `200.1` as a bug. Adding or
removing a percentage (tax, tip, discount) is the main reason people press
`%`, so the calculator should follow that convention.

ADR-0013's other decisions (`pow`, `sqrt`, the `pct` id, symbol, label and
precedence, `invalid_operand`, the keypad row) are unchanged. This ADR
replaces only its percent rule.

## Decision

A percent is either **relative** or **standalone**:

- **Relative:** when the right operand of `+` or `−` *is* a percent node
  `b%`, that percent is taken of the left operand `a`:
  - `a + b%` = `a + a × b / 100`, so `200 + 10%` = `220`;
  - `a − b%` = `a − a × b / 100`, so `200 − 10%` = `180`.
- **Standalone:** everywhere else, `b%` = `b / 100`, as before:
  - `a × b%` = `a × b / 100`, so `50 × 10%` = `5`;
  - `a ÷ b%` = `a ÷ (b / 100)`, so `50 ÷ 10%` = `500`;
  - `10%` = `0.1`, `sqrt(10%)` = `sqrt(0.1)`, `2^50%` = `2^0.5`.

`a` is the **whole left operand of that `+`/`−` in the syntax tree**,
after the usual precedence and left associativity, and `b` is the
operand of `%`. Precedence is unchanged (`pct` is 5, the tightest), so
the rule changes values, never the shape of the tree. This matches the
running total of a phone calculator, where `%` applies to what is already
on the display.

"Is a percent node" means the right operand is exactly `b%`. Anything
that wraps or extends it makes it standalone: parentheses, unary minus,
a function, or a tighter operator.

### Edge cases

| Expression | Tree | Result | Why |
|---|---|---|---|
| `200 + 10%` | `(add 200 (pct 10))` | `220` | relative |
| `200 - 10%` | `(sub 200 (pct 10))` | `180` | relative |
| `50 * 10%` | `(mul 50 (pct 10))` | `5` | standalone |
| `50 / 10%` | `(div 50 (pct 10))` | `500` | standalone |
| `10%` | `(pct 10)` | `0.1` | standalone |
| `100 + 10% + 10%` | `(add (add 100 (pct 10)) (pct 10))` | `121` | chained: `110 + 11` |
| `5 - 3 + 10%` | `(add (sub 5 3) (pct 10))` | `2.2` | `a` is the running total `2` |
| `2 * 100 + 10%` | `(add (mul 2 100) (pct 10))` | `220` | `a` is the whole left operand `200` |
| `100 + 2 * 10%` | `(add 100 (mul 2 (pct 10)))` | `100.2` | right operand is a product: standalone |
| `200 + 10% * 3` | `(add 200 (mul (pct 10) 3))` | `200.3` | right operand is a product: standalone |
| `(200 + 10%)` | `(add 200 (pct 10))` | `220` | parentheses around the sum change nothing |
| `200 + (10%)` | `(add 200 (paren (pct 10)))` | `200.1` | parentheses make the percent standalone |
| `200 + (50 + 10%)` | | `255` | the inner sum is relative to `50` |
| `10%%` | `(pct (pct 10))` | `0.001` | standalone twice |
| `200 + 10%%` | `(add 200 (pct (pct 10)))` | `200.2` | outer `%` relative, inner standalone: `b` = `0.1` |
| `-200 + 10%` | `(add (neg 200) (pct 10))` | `-220` | `a` is `-200` |
| `200 + -10%` | `(add 200 (neg (pct 10)))` | `199.9` | unary minus wraps the percent: standalone |
| `200 - -10%` | `(sub 200 (neg (pct 10)))` | `200.1` | likewise |
| `sqrt(10%)` | | `sqrt(0.1)` | standalone |
| `4 + sqrt(16)%` | `(add 4 (pct (sqrt 16)))` | `4.16` | relative, `b` = `sqrt(16)` = `4` |
| `2 ^ 50%` | `(pow 2 (pct 50))` | `2^0.5` | standalone |
| `0 + 10%` | | `0` | |
| `200 + 0%` | | `200` | |

**Continuing from a result in the UI.** After `200 + 10% =` shows `220`,
pressing `+ 10 % =` sends `220 + 10%` and gives `242`, as on a phone
calculator. The UI sends the exact previous result (ADR-0012), so the
percentage is taken of the exact value, not of the shortened display.

### Errors and precision

- The percentage `a × b / 100` is rounded once to the configured precision
  (ADR-0011); the sum or difference is rounded again, like any operation.
- An error while computing the percentage (e.g. `overflow`) is reported
  with the span of the `b%` node; an error in the sum or difference with
  the span of the `+`/`−` expression. Errors inside `a` or `b` keep their
  own spans.

### Where the rule lives

The math stays in `ops/` (AGENTS.md §4):

- The `pct` operation gains a *relative* form: given a base `a` and `b`,
  it computes `a × b / 100`.
- `add` and `sub` are marked as taking a relative right operand.
- The evaluator asks the registry whether an infix operation and the
  operation of its right operand form a relative pair, and if so asks the
  registry for the relative value. It does no arithmetic itself.

The parser and the API contract are unchanged: the tree is the same, and
`GET /v1/operations` publishes the same metadata. The frontend builds the
same expressions and does no arithmetic.

## Consequences

- `200 + 10%` = `220`: the result users expect from a calculator.
- The meaning of `%` depends on its context, which ADR-0013 wanted to
  avoid. The rule is narrow (only a percent written directly as the right
  operand of `+` or `−`) and parentheses give back the plain `b / 100`:
  `200 + (10%)` = `200.1`.
- `200 + -10%` is `199.9`, not `180`. Writing `200 - 10%` gives `180`. A
  later ADR could make unary minus transparent if users expect otherwise.
- API clients that relied on `200 + 10%` = `200.1` see a different result.
  The API is pre-1.0 (`0.x`), so no version bump of the endpoint is needed.
- ADR-0013's percent rule is superseded by this ADR; the rest of ADR-0013
  stays in force.
