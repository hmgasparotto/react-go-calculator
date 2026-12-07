import { setupServer } from 'msw/node';

/**
 * MSW server for tests. It starts with no handlers: each test declares the
 * API responses it needs with `server.use(...)`, and any unhandled request
 * fails the test.
 */
export const server = setupServer();
