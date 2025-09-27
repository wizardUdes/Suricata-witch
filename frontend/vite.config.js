import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import path from 'path'

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [
    vue()
  ],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src')
    }
  },
  define: {
    // 解决sockjs-client的'global is not defined'错误
    global: {}
  },
  server: {
    host: "192.168.47.143",
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:8080/api/',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api/, '')
      }
    }
  },
  build: {
    outDir: 'dist',
    assetsDir: 'assets',
    sourcemap: false,
    chunkSizeWarningLimit: 1500,
    minify: 'esbuild',
    target: 'es2015',
    rollupOptions: {
      external: [],
      output: {
        manualChunks: {
          'element-plus': ['element-plus']
        }
      }
    }
  },
  optimizeDeps: {
    include: ['element-plus', '@element-plus/icons-vue'],
    exclude: ['element-plus/es']
  }
})
