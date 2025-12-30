import { get, post, put } from './api'

// 认证服务
export const authService = {
  // 用户登录
  login: async (username, password) => {
    const response = await post('/auth/login', { username, password })
    if (response.code === 200 && response.data) {
      // 保存token到本地存储
      localStorage.setItem('token', response.data.token)
      localStorage.setItem('user', JSON.stringify(response.data.user))
    }
    return response
  },

  // 用户登出
  logout: async () => {
    try {
      await post('/auth/logout')
    } finally {
      // 无论API返回什么结果，都清除本地存储的token和用户信息
      localStorage.removeItem('token')
      localStorage.removeItem('user')
    }
  },

  // 获取当前用户信息
  getProfile: async () => {
    return get('/auth/profile')
  },

  // 更新用户信息
  updateProfile: async (userData) => {
    const response = await put('/auth/profile', userData)
    if (response.code === 200 && response.data) {
      // 更新本地存储的用户信息
      localStorage.setItem('user', JSON.stringify(response.data))
    }
    return response
  },

  // 获取当前登录用户
  getCurrentUser: () => {
    const userStr = localStorage.getItem('user')
    return userStr ? JSON.parse(userStr) : null
  },

  // 检查用户是否已登录
  isAuthenticated: () => {
    return !!localStorage.getItem('token')
  }
}