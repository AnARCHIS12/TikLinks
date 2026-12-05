import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  // Sortie embarquée dans le binaire Go ; /assets reste aux icônes et polices.
  build: { outDir: '../backend/web/dist', emptyOutDir: true, assetsDir: 'app' },
  server: {
    port: 5173,
    proxy: {
      // Le backend Go répond sur le port 4242
      '/api': {
        target: 'http://localhost:4242',
        changeOrigin: false,
      },
      '/assets': {
        target: 'http://localhost:4242',
        changeOrigin: false,
      },
    },
  },
  test: {
    environment: 'jsdom',
    globals: true,
  },
})
