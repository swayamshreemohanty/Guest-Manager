/// <reference types="vitest" />
import path from 'node:path'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// URL prefix for a deployment under a path, e.g. VITE_BASE_PATH=/guest_manager.
const rawBase = (process.env.VITE_BASE_PATH ?? '').trim().replace(/^\/*|\/*$/g, '')
const BASE = rawBase ? `/${rawBase}/` : '/'

const API_TARGET = process.env.VITE_API_TARGET ?? 'http://localhost:8080'

export default defineConfig({
  base: BASE,
  plugins: [react()],
  resolve: {
    alias: { '@': path.resolve(__dirname, './src') },
  },
  build: {
    rollupOptions: {
      output: {
        manualChunks: {
          react: ['react', 'react-dom', 'react-router-dom'],
          redux: ['@reduxjs/toolkit', 'react-redux'],
          motion: ['framer-motion', 'gsap'],
          radix: [
            '@radix-ui/react-checkbox',
            '@radix-ui/react-dialog',
            '@radix-ui/react-dropdown-menu',
            '@radix-ui/react-label',
            '@radix-ui/react-select',
            '@radix-ui/react-slot',
          ],
        },
      },
    },
  },
  server: {
    port: 5173,
    proxy: {
      // Trailing slashes matter: a bare '/c' would also swallow '/contacts'.
      '/api/': { target: API_TARGET, changeOrigin: true },
      '/c/': { target: API_TARGET, changeOrigin: true },
      '/swagger/': { target: API_TARGET, changeOrigin: true },
    },
  },
  test: {
    globals: true,
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    css: false,
  },
})
