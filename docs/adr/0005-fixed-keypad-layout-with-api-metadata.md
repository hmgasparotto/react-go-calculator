# ADR-0005: Fixed keypad layout fed by operation metadata from the API

- Status: Accepted
- Date: 2026-12-07

## Context

`GET /v1/operations` (ADR-0003) describes every supported operation. The
keypad could be fully generated from that list, or laid out by hand.
A fully generated keypad adapts automatically but gives up deliberate
visual design; a fully hard-coded one needs a frontend release for every
new operation.

## Decision

The React app defines a **fixed layout that places known operation ids**
(e.g. `sqrt` in the top row). Labels, symbols and insertion behaviour for
those buttons come from the API metadata, not from frontend constants.

Operations returned by the API that the layout does not place are shown
automatically in a **"more functions" panel**.

## Consequences

- The main keypad stays intentionally designed and stable.
- New backend operations are usable immediately, without a frontend
  release, via the "more functions" panel; promoting one to the main
  keypad is a small layout change.
- If the layout references an id the API no longer returns, that button is
  hidden (and logged), so the UI never offers an unsupported operation.
- Frontend tests cover the layout against a fixture of operation metadata.
