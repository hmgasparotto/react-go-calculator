# ADR-0006: Single public origin behind nginx

- Status: Accepted
- Date: 2026-12-07

## Context

The React frontend and the Go calculator service are deployed as two
separate containers. The browser must reach both. Two shapes were
considered:

1. **One public origin**: nginx serves the React build and forwards
   `/api/*` to the Go service, which has no public port.
2. **Two public origins** (e.g. `app.example.com` and `api.example.com`):
   both services exposed, with CORS between them.

## Decision

The application is exposed through **one public origin (one host and
port)**. Nginx in the web container:

- serves the React static build at `/`;
- forwards `/api/*` to the calculator service on the internal network,
  **stripping the `/api` prefix** (the service serves `/v1/...` and does
  not know where it is mounted publicly);
- reads the upstream address from an environment variable at container
  start; it is never hard-coded.

The frontend always calls relative `/api/...` URLs. During development the
Vite dev server proxies `/api` to the Go service the same way.

### Decision point 1: the Go service is not reachable from the internet

Only nginx is published. The calculator service listens only on the
internal network. This keeps its attack surface minimal and lets it rely
on a known, trusted proxy in front of it (e.g. for `X-Forwarded-*`
headers). Any new public entry point to the service must go through the
proxy layer.

### Decision point 2: one place for cross-cutting concerns

The proxy is the single, well-defined place for concerns that apply to
all traffic: TLS termination, compression, security headers, request size
limits, rate limiting and request-ID generation. Services do not
re-implement these individually; they implement only their own domain
behaviour and validation.

### Deliberate coupling

Routing `/api` through the web container **couples web and API
availability and deployment configuration**. This is a coupling **we
consciously accept** for the current size of the system, in exchange for
the two decision points above and for no CORS, one TLS certificate,
simpler cookies and a frontend build that needs no environment-specific
configuration.

It is not an accident of implementation. It must be revisited (with a new
ADR) when any of the following becomes true:

- the system gains more services or more routing rules than a minimal
  nginx config comfortably holds — move routing to a dedicated gateway
  (Kubernetes Ingress, cloud load balancer) and leave nginx serving files
  only;
- the API gets external consumers needing its own domain, versioning,
  documentation and rate-limit policy;
- web and API need independent availability guarantees.

Because the browser only ever calls relative `/api/...` URLs, none of
these changes require changes to the React or Go code.

## Consequences

- No CORS configuration and no preflight requests.
- Nginx is on the path of every API call: it is a potential single point
  of failure and must run with more than one replica and health checks
  in production.
- Caching, rate limiting and logging rules distinguish traffic by path
  (`/api/*` vs. static files), not by host. Static assets are cached
  aggressively; API responses are not cached.
- Nginx forwards `X-Forwarded-For`, `X-Forwarded-Proto` and a request ID;
  the Go service trusts these headers only from the proxy.
- Responses from the Go service avoid absolute URLs; where a public URL is
  unavoidable (e.g. OpenAPI `servers`), it comes from configuration.
- For local debugging, a dev-only `compose.override.yaml` publishes the Go
  service's port; production configuration never does.
