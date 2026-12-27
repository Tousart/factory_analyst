import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Адрес grpc-gateway сервиса для запуска на машине разработчика (npm run dev).
// В Docker запросы к API проксирует Nginx (nginx.conf).
const gateway = 'http://localhost:8082'
// Тестовый продюсер (make fakerun или cd test_producer && go run .).
const producer = 'http://localhost:8090'
const prometheus = 'http://localhost:9090'

export default defineConfig({
  plugins: [react()],
  server: {
    port: 3000,
    proxy: {
      '/v1': gateway,
      '/admin': gateway,
      '/producer': { target: producer, rewrite: (path) => path.replace(/^\/producer/, '') },
      // Как и в nginx.conf, открыт только путь правил алертов.
      '/prometheus/api/v1/rules': { target: prometheus, rewrite: (path) => path.replace(/^\/prometheus/, '') },
    },
  },
})
