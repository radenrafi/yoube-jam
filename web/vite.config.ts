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
    // The backend makes a browser on this machine the host, and everything here
    // reaches it from 127.0.0.1. It needs the real address (xfwd) and the Host
    // the browser used (changeOrigin off) to tell guests on the LAN apart.
    proxy: {
      '/ws': { target: 'ws://localhost:8765', ws: true, xfwd: true, changeOrigin: false },
      '/api': { target: 'http://localhost:8765', xfwd: true, changeOrigin: false },
    },
  },
})
