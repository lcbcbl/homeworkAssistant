// API服务配置
const API_BASE_URL = 'http://localhost:8080/api/v1'

// 请求超时时间
const TIMEOUT = 10000

// 创建自定义请求头
const createHeaders = () => {
  const token = localStorage.getItem('token')
  return {
    'Content-Type': 'application/json',
    ...(token ? { 'Authorization': `Bearer ${token}` } : {})
  }
}

// 基础请求函数
const request = async (url, options = {}) => {
  const config = {
    method: 'GET',
    headers: createHeaders(),
    timeout: TIMEOUT,
    ...options
  }

  try {
    const response = await fetch(`${API_BASE_URL}${url}`, config)
    
    // 检查是否为401未授权
    if (response.status === 401) {
      // 清除本地存储的token和用户信息
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      // 跳转到登录页面
      window.location.href = '/login'
      throw new Error('Token expired, please login again')
    }
    
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`)
    }

    const data = await response.json()
    return data
  } catch (error) {
    console.error('API request error:', error)
    throw error
  }
}

// GET请求
export const get = (url, params = {}) => {
  const queryString = new URLSearchParams(params).toString()
  const fullUrl = queryString ? `${url}?${queryString}` : url
  return request(fullUrl)
}

// POST请求
export const post = (url, data = {}) => {
  return request(url, {
    method: 'POST',
    body: JSON.stringify(data)
  })
}

// PUT请求
export const put = (url, data = {}) => {
  return request(url, {
    method: 'PUT',
    body: JSON.stringify(data)
  })
}

// DELETE请求
export const del = (url) => {
  return request(url, {
    method: 'DELETE'
  })
}