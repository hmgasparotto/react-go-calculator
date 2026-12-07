import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

// The browser always calls relative /api URLs. In development the Vite
// server forwards them to the Go service, stripping the /api prefix the
// same way nginx does in production.
const apiTarget = process.env.API_TARGET ?? 'http://localhost:8080';

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: apiTarget,
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api/, ''),
      },
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    css: { modules: { classNameStrategy: 'non-scoped' } },
  },
});
