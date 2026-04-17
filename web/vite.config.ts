import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

const backendUrl = process.env.BACKEND_URL ?? 'https://localhost:8443'

export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    host: '0.0.0.0',
    proxy: {
      '/api':    { target: backendUrl, changeOrigin: true, secure: false },
      '/ingest': { target: backendUrl, changeOrigin: true, secure: false },
      '/health': { target: backendUrl, changeOrigin: true, secure: false },
      '/ready':  { target: backendUrl, changeOrigin: true, secure: false },
    },
  },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    rollupOptions: {
      output: {
        manualChunks: {
          vendor: ['react', 'react-dom', 'react-router-dom'],
          charts: ['recharts'],
        },
      },
    },
  },
})
