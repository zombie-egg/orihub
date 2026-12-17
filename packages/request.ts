// Adapted from vue3-vant-mobile 3.9.1
import type { InternalAxiosRequestConfig } from 'axios'
import axios from 'axios'
export const role = import.meta.env.MODE
export const base = role === 'app' ? 'customer' : role
export const key = 'orihub-' + role
export const REQUEST_TOKEN_KEY = 'x-token'
const request = axios.create({ baseURL: '/api/', timeout: 15000 })
function requestHandler(config: InternalAxiosRequestConfig) {
  const savedToken = localStorage.getItem(key)
  if (savedToken) config.headers[REQUEST_TOKEN_KEY] = savedToken
  if (config.method === 'post' && !config.headers['Idempotency-Key'])
    config.headers['Idempotency-Key'] = crypto.randomUUID()
  return config
}
function errorHandler(error: any) {
  if (error.response?.status === 401 && localStorage.getItem(key)) {
    localStorage.removeItem(key)
    location.replace(import.meta.env.BASE_URL)
  }
  return Promise.reject(
    new Error(error.response?.data?.msg || '网络异常，请检查服务连接'),
  )
}
request.interceptors.request.use(requestHandler, errorHandler)
function responseHandler(response: { data: any }) {
  return response.data.data
}
request.interceptors.response.use(responseHandler, errorHandler)
export const get = (url: string): Promise<any> => request.get(url)
export const post = (url: string, x: any = {}): Promise<any> =>
  request.post(url, x)
export default request
