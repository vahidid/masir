import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// The app serves /api and /app. For work in a browser, run `make dev`.
export default defineConfig({
  plugins: [react()],
  build: { target: 'safari16', chunkSizeWarningLimit: 700 },
  server: { proxy: { '/api': 'http://127.0.0.1:29880', '/app': 'http://127.0.0.1:29880' } },
})
