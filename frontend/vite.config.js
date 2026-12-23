import { readFileSync } from 'node:fs'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue({ template: { compilerOptions: { isCustomElement: (tag) => tag === 'altcha-widget' } } })],
  define: {
    __APP_VERSION__: JSON.stringify(JSON.parse(readFileSync(new URL('./package.json', import.meta.url))).version),
  },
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
