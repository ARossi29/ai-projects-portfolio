import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        // Prevent proxy from buffering SSE responses
        configure: (proxy) => {
          proxy.on('proxyRes', (proxyRes) => {
            // Disable http-proxy's internal buffering for SSE
            if (proxyRes.headers['content-type'] === 'text/event-stream') {
              proxyRes.headers['cache-control'] = 'no-cache, no-store, must-revalidate'
            }
          })
        },
      },
    },
  },
})
