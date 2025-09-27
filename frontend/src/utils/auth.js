// 用于处理认证相关的工具函数

/**
 * 获取存储在localStorage中的token
 * @returns {string} token值
 */
export function getToken() {
  return localStorage.getItem('token') || ''
}

/**
 * 设置token到localStorage
 * @param {string} token - 要存储的token值
 */
export function setToken(token) {
  localStorage.setItem('token', token)
}

/**
 * 移除localStorage中存储的token
 */
export function removeToken() {
  localStorage.removeItem('token')
}