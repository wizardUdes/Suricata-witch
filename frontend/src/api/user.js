import request from '@/utils/request'

export function login(data) {
  return request({
    url: '/v1/auth/login',
    method: 'post',
    data
  })
}

/**
 * 获取用户信息
 * @returns {Promise}
 */
export function getUserInfo() {
  return request({
    url: '/v1/user/info',
    method: 'get'
  })
}

/**
 * 退出登录
 * @returns {Promise}
 */
export function logout() {
  return request({
    url: '/v1/auth/logout',
    method: 'post'
  })
}

/**
 * 修改当前用户密码
 * @param {Object} data { old_password, new_password }
 * @returns {Promise}
 */
export function changeMyPassword(data) {
  return request({
    url: '/v1/auth/change-password',
    method: 'put',
    data
  })
}