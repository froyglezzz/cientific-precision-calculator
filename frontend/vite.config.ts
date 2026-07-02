import { defineConfig } from 'vitest/config'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// The frontend ALWAYS calls the API at the relative path "/api/*". This single
// convention works in every environment:
//   - dev:    Vite's proxy (below) forwards "/api" to the Go backend, so the
//             browser makes same-origin requests and CORS never gets involved.
//   - Docker: nginx reverse-proxies "/api" to the backend container.
// Point the dev proxy elsewhere with VITE_API_PROXY_TARGET if needed.
const API_PROXY_TARGET = process.env.VITE_API_PROXY_TARGET ?? 'http://localhost:8080'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: API_PROXY_TARGET,
        changeOrigin: true,
      },
    },
  },
  // Vitest configuration, co-located with the Vite config (the idiomatic setup
  // so tests and app share one resolver/transform pipeline).
  test: {
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    css: true,
    coverage: {
      provider: 'v8',
      reporter: ['text', 'html'],
      include: ['src/**/*.{ts,tsx}'],
      exclude: [
        'src/**/*.test.{ts,tsx}',
        'src/test/**',
        'src/main.tsx',
        'src/vite-env.d.ts',
      ],
    },
  },
})
