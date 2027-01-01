import axios, { type AxiosInstance, type AxiosRequestConfig, type AxiosResponse } from 'axios'
import { ElMessage } from 'element-plus'
import router from '@/router'

/**
 * 通用 API 响应类型
 */
export interface ApiResponse<T = unknown> {
  code: number
  message: string
  data: T
}

/**
 * 扩展 AxiosRequestConfig，支持泛型响应类型
 */
export interface RequestConfig<T = unknown> extends AxiosRequestConfig {
  // 可以添加自定义配置
}

/**
 * 创建类型化的请求实例
 */
const request: AxiosInstance = axios.create({
  baseURL: '/api',
  timeout: 10000
})

// 请求拦截器
request.interceptors.request.use(
  (config) => {
    const token = sessionStorage.getItem('token')
    if (token) {
      config.headers['Authorization'] = 'Bearer ' + token
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 清理本地登录态并跳转登录页（401/Session 失效时调用）
function redirectToLogin(message?: string) {
  sessionStorage.removeItem('token')
  sessionStorage.removeItem('user')
  ElMessage.error(message || '登录已过期，请重新登录')
  if (router.currentRoute.value.path !== '/login') {
    router.push({ path: '/login' })
  }
}

// 响应拦截器
request.interceptors.response.use(
  (response: AxiosResponse<ApiResponse>) => {
    const { data } = response

    // 处理失败响应（Go 后端业务失败为 HTTP 200 + flag:false/code:0）
    if (data && data.code !== 20000 && data.code !== 200) {
      const msg = data.message || '操作失败'
      const busyMsg = String(msg)
      // 登录已过期/会话失效
      if (data.code === 40001 || data.code === 401 || /未登录|Token无效|Token已过期|Session已过期/i.test(busyMsg)) {
        redirectToLogin(msg)
        return response
      }

      const method = String(response.config?.method || 'get').toLowerCase()
      const url = String(response.config?.url || '')
      // 写操作大多由页面自行弹错（避免重复 Toast），仅列表 GET 与登录接口由拦截器统一提示
      if (method === 'get' || url.includes('/users/login')) {
        ElMessage.error(msg)
      }
    }

    return response
  },
  (error) => {
    // 网络错误或服务器错误
    const status = error.response?.status
    const message = error.response?.data?.message || error.message || '请求失败'
    if (status === 401) {
      // Go JWT 中间件返回 HTTP 401
      redirectToLogin(message)
      return Promise.reject(error)
    }
    if (status === 403) {
      ElMessage.error(message || '权限不足')
      return Promise.reject(error)
    }
    ElMessage.error(message)
    return Promise.reject(error)
  }
)

export default request
