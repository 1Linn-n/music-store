import axios from 'axios'
import { useAuthStore } from '../store/auth'

/**
 * HTTP-клиент для обращения к API Gateway (NGINX).
 * Базовый URL берётся из переменной VITE_API_BASE_URL (docker-compose.yml).
 */
export const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080',
  timeout: 10_000,
  headers: { 'Content-Type': 'application/json' },
})

api.interceptors.request.use((cfg) => {
  const token = useAuthStore.getState().accessToken
  if (token) {
    cfg.headers.Authorization = `Bearer ${token}`
  }
  return cfg
})

api.interceptors.response.use(
  (r) => r,
  (err) => {
    if (err.response?.status === 401) {
      useAuthStore.getState().clear()
    }
    return Promise.reject(err)
  },
)
