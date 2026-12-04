import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  build: {
    outDir: '../server/web/dist',
    emptyOutDir: true,
  },
  server: {
    host: true,
    proxy: {
      '/ws': { target: 'ws://localhost:8765', ws: true },
      '/api': 'http://localhost:8765',
    },
  },
})
