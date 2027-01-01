import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import './router/guard'
import 'normalize.css/normalize.css'
import { createPinia } from 'pinia'
import { i18n } from './locales'
import VueClickAway from 'vue3-click-away'
import defaultCover from '@/assets/default-cover.jpg'
import { registerSvgIcon } from '@/icons'
import { registerObSkeleton } from '@/components/LoadingSkeleton'
// 注入 vite-plugin-svg-icons 生成的 SVG sprite（必须在入口文件引入）
import 'virtual:svg-icons-register'
import 'element-plus/dist/index.css'
import '@/styles/index.scss'
import { components, plugins } from './plugins/element-plus'
import piniaPluginPersistedstate from 'pinia-plugin-persistedstate'
import infiniteScroll from 'vue3-infinite-scroll-better'
import v3ImgPreview from 'v3-img-preview'
import lazyPlugin from 'vue3-lazy'
import api from './api/api'
import axios from 'axios'
import { useUserStore } from '@/stores/user'

const pinia = createPinia()
pinia.use(piniaPluginPersistedstate)
export const app = createApp(App)
  .use(router)
  .use(pinia)
  .use(i18n)
  .use(VueClickAway)
  .use(infiniteScroll)
  .use(v3ImgPreview, {})
  .use(lazyPlugin, {
    loading: defaultCover,
    error: defaultCover
  })
const userStore = useUserStore()
axios.interceptors.request.use((config: any) => {
  config.headers['Authorization'] = 'Bearer ' + sessionStorage.getItem('token')
  return config
})
const proxy = app.config.globalProperties
axios.interceptors.response.use(
  (response) => {
    if (response.data.flag) {
      return response
    }
    const clearLogin = () => {
      if (userStore.userInfo !== '') {
        userStore.userInfo = ''
        userStore.token = ''
        userStore.accessArticles = []
      }
      sessionStorage.removeItem('token')
    }
    switch (response.data.code) {
      case 50000:
      case 500: {
        proxy.$notify({
          title: 'Error',
          message: response.data.message || '系统异常',
          type: 'error'
        })
        break
      }
      case 40001:
      case 401: {
        proxy.$notify({
          title: 'Error',
          message: response.data.message || '用户未登录',
          type: 'error'
        })
        clearLogin()
        break
      }
      default: {
        if (response.data.code === 0 && /未登录|Token无效|Token已过期|Session已过期/i.test(response.data.message || '')) {
          clearLogin()
        }
        proxy.$notify({
          title: 'Error',
          message: response.data.message,
          type: 'error'
        })
        break
      }
    }
    return response
  },
  (error) => {
    const status = error.response?.status
    if (status === 401) {
      if (userStore.userInfo !== '') {
        userStore.userInfo = ''
        userStore.token = ''
        userStore.accessArticles = []
      }
      sessionStorage.removeItem('token')
      proxy.$notify({
        title: 'Error',
        message: error.response?.data?.message || '登录已过期，请重新登录',
        type: 'error'
      })
    } else if (status === 429) {
      proxy.$notify({
        title: 'Error',
        message: error.response?.data?.message || '请求过于频繁，请稍后再试',
        type: 'error'
      })
    }
    return Promise.reject(error)
  }
)
components.forEach((component) => {
  app.component(component.name, component)
})
plugins.forEach((plugin) => {
  app.use(plugin)
})
registerSvgIcon(app)
registerObSkeleton(app)
app.mount('#app')
if (import.meta.env.DEV) {
  console.log('%c 网站作者:七七', 'color:#bada55')
  console.log('%c qq:2316364297', 'color:#bada55')
}
if (import.meta.env.PROD) {
  api.report()
}
