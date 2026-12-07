import createClient from 'openapi-fetch';
import type { components, paths } from './schema.gen';

/**
 * Public mount point of the API. The browser only ever calls this relative
 * path on its own origin; routing it to the Go service is the job of the
 * proxy (nginx in production, Vite in development).
 */
export const API_BASE_PATH = '/api';

/** Typed client for the calculator API, generated from api/openapi.yaml. */
export const apiClient = createClient<paths>({
  baseUrl: new URL(API_BASE_PATH, window.location.origin).toString(),
  // Resolve fetch at call time (not at module load) so request mocking in
  // tests (MSW) and any later instrumentation see every request.
  fetch: (request) => globalThis.fetch(request),
});

export type Problem = components['schemas']['Problem'];
export type Operation = components['schemas']['Operation'];
export type Span = components['schemas']['Span'];
