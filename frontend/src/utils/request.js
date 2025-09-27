import axios from 'axios'
import { ElMessage, ElMessageBox } from 'element-plus'
import Cookies from 'js-cookie'
import router from '@/router'

// 创建axios实例
const service = axios.create({
  baseURL: '/api',
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器
service.interceptors.request.use(
  config => {
    const token = Cookies.get('token')
    console.log('请求拦截器 - URL:', config.url, 'Token:', token ? '存在' : '不存在')
    if (token) {
      config.headers['Authorization'] = `Bearer ${token}`
      console.log('已设置Authorization头:', config.headers['Authorization'])
    } else {
      console.log('未找到token，未设置Authorization头')
    }
    return config
  },
  error => {
    console.error('请求错误:', error)
    return Promise.reject(error)
  }
)

// 响应拦截器
service.interceptors.response.use(
  response => {
    const res = response.data
    
    // 检查响应是否成功
    if (res.code !== 0) {
      // 认证相关错误码，直接重定向到登录页
      if (res.code === 401) {
        ElMessage({
          message: res.message || '认证失败，请重新登录',
          type: 'error',
          duration: 3000
        })
        Cookies.remove('token')
        router.push('/login')
        return Promise.reject(new Error(res.message || '认证失败'))
      } else {
        ElMessage({
          message: res.message || '请求失败',
          type: 'error',
          duration: 3000
        })
      }
      return Promise.reject(new Error(res.message || '请求失败'))
    }
    return res
  },
  error => {
    console.error('响应错误:', error)
    let message = '请求失败'
    
    if (error.response) {
      switch (error.response.status) {
        case 401:
          message = '认证失败，请重新登录'
          Cookies.remove('token')
          router.push('/login')
          break
        case 403:
          message = '权限不足'
          break
        case 404:
          message = '请求的资源不存在'
          break
        case 500:
          message = '服务器内部错误'
          break
        default:
          message = error.response.data?.message || '请求失败'
      }
    } else if (error.request) {
      message = '网络连接失败'
    }
    
    ElMessage({
      message,
      type: 'error',
      duration: 3000
    })
    return Promise.reject(error)
  }
)

export default service