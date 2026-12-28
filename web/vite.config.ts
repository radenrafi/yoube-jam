import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

// DEV_BACKEND=localhost:8766 npm run dev: a second backend, next to the one on 8765
const backend = process.env.DEV_BACKEND ?? 'localhost:8765'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  build: {
    outDir: '../server/web/dist',
    emptyOutDir: true,
  },
  server: {
    host: true,
    proxy: {
      '/ws': { target: `ws://${backend}`, ws: true },
      '/api': `http://${backend}`,
    },
  },
})
