import request from '@/utils/request'

// ==================== 用户管理 API ====================

/**
 * 获取用户列表
 * @param {Object} params 查询参数
 * @returns {Promise}
 */
export function getUserList(params) {
  return request({
    url: '/v1/admin/users',
    method: 'get',
    params
  })
}

/**
 * 创建用户
 * @param {Object} data 用户信息
 * @returns {Promise}
 */
export function createUser(data) {
  return request({
    url: '/v1/admin/users',
    method: 'post',
    data
  })
}

/**
 * 获取用户详情
 * @param {string} id 用户ID
 * @returns {Promise}
 */
export function getUserDetail(id) {
  return request({
    url: `/v1/admin/users/${id}`,
    method: 'get'
  })
}

/**
 * 更新用户
 * @param {string} id 用户ID
 * @param {Object} data 用户信息
 * @returns {Promise}
 */
export function updateUser(id, data) {
  return request({
    url: `/v1/admin/users/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除用户
 * @param {string} id 用户ID
 * @returns {Promise}
 */
export function deleteUser(id) {
  return request({
    url: `/v1/admin/users/${id}`,
    method: 'delete'
  })
}

/**
 * 更新用户状态
 * @param {string} id 用户ID
 * @param {number} status 状态值
 * @returns {Promise}
 */
export function updateUserStatus(id, status) {
  return request({
    url: `/v1/admin/users/${id}/status`,
    method: 'patch',
    data: { status }
  })
}

/**
 * 修改密码
 * @param {string} id 用户ID
 * @param {Object} data 密码信息
 * @returns {Promise}
 */
export function changePassword(id, data) {
  return request({
    url: `/v1/admin/users/${id}/password`,
    method: 'put',
    data
  })
}

/**
 * 重置密码
 * @param {string} id 用户ID
 * @param {Object} data 新密码
 * @returns {Promise}
 */
export function resetPassword(id, data) {
  return request({
    url: `/v1/admin/users/${id}/reset-password`,
    method: 'put',
    data
  })
}

/**
 * 获取用户角色
 * @param {string} id 用户ID
 * @returns {Promise}
 */
export function getUserRoles(id) {
  return request({
    url: `/v1/admin/users/${id}/roles`,
    method: 'get'
  })
}

/**
 * 分配角色
 * @param {string} id 用户ID
 * @param {Array} roleIds 角色ID数组
 * @returns {Promise}
 */
export function assignRoles(id, roleIds) {
  return request({
    url: `/v1/admin/users/${id}/roles`,
    method: 'put',
    data: roleIds
  })
}

/**
 * 获取用户权限
 * @param {string} id 用户ID
 * @returns {Promise}
 */
export function getUserPermissions(id) {
  return request({
    url: `/v1/admin/users/${id}/permissions`,
    method: 'get'
  })
}

/**
 * 批量更新用户
 * @param {Object} data 批量更新数据
 * @returns {Promise}
 */
export function batchUpdateUsers(data) {
  return request({
    url: '/v1/admin/users/batch-update',
    method: 'post',
    data
  })
}

/**
 * 批量删除用户
 * @param {Object} data 批量删除数据
 * @returns {Promise}
 */
export function batchDeleteUsers(data) {
  return request({
    url: '/v1/admin/users/batch-delete',
    method: 'post',
    data
  })
}

// ==================== 角色管理 API ====================

/**
 * 获取角色列表
 * @param {Object} params 查询参数
 * @returns {Promise}
 */
export function getRoleList(params) {
  return request({
    url: '/v1/admin/roles',
    method: 'get',
    params
  })
}

/**
 * 创建角色
 * @param {Object} data 角色信息
 * @returns {Promise}
 */
export function createRole(data) {
  return request({
    url: '/v1/admin/roles',
    method: 'post',
    data
  })
}

/**
 * 获取角色详情
 * @param {string} id 角色ID
 * @returns {Promise}
 */
export function getRoleDetail(id) {
  return request({
    url: `/v1/admin/roles/${id}`,
    method: 'get'
  })
}

/**
 * 更新角色
 * @param {string} id 角色ID
 * @param {Object} data 角色信息
 * @returns {Promise}
 */
export function updateRole(id, data) {
  return request({
    url: `/v1/admin/roles/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除角色
 * @param {string} id 角色ID
 * @returns {Promise}
 */
export function deleteRole(id) {
  return request({
    url: `/v1/admin/roles/${id}`,
    method: 'delete'
  })
}

/**
 * 更新角色状态
 * @param {string} id 角色ID
 * @param {number} status 状态值
 * @returns {Promise}
 */
export function updateRoleStatus(id, status) {
  return request({
    url: `/v1/admin/roles/${id}/status`,
    method: 'patch',
    data: { status }
  })
}

/**
 * 获取角色用户
 * @param {string} id 角色ID
 * @returns {Promise}
 */
export function getRoleUsers(id) {
  return request({
    url: `/v1/admin/roles/${id}/users`,
    method: 'get'
  })
}

/**
 * 获取角色权限
 * @param {string} id 角色ID
 * @returns {Promise}
 */
export function getRolePermissions(id) {
  return request({
    url: `/v1/admin/roles/${id}/permissions`,
    method: 'get'
  })
}

/**
 * 分配权限
 * @param {string} id 角色ID
 * @param {Array} permissionIds 权限ID数组
 * @returns {Promise}
 */
export function assignPermissions(id, permissionIds) {
  return request({
    url: `/v1/admin/roles/${id}/permissions`,
    method: 'put',
    data: permissionIds
  })
}

/**
 * 批量更新角色
 * @param {Object} data 批量更新数据
 * @returns {Promise}
 */
export function batchUpdateRoles(data) {
  return request({
    url: '/v1/admin/roles/batch-update',
    method: 'post',
    data
  })
}

/**
 * 批量删除角色
 * @param {Object} data 批量删除数据
 * @returns {Promise}
 */
export function batchDeleteRoles(data) {
  return request({
    url: '/v1/admin/roles/batch-delete',
    method: 'post',
    data
  })
}

// ==================== 权限管理 API ====================

/**
 * 获取权限列表
 * @param {Object} params 查询参数
 * @returns {Promise}
 */
export function getPermissionList(params) {
  return request({
    url: '/v1/admin/permissions',
    method: 'get',
    params
  })
}

/**
 * 创建权限
 * @param {Object} data 权限信息
 * @returns {Promise}
 */
export function createPermission(data) {
  return request({
    url: '/v1/admin/permissions',
    method: 'post',
    data
  })
}

/**
 * 获取权限详情
 * @param {string} id 权限ID
 * @returns {Promise}
 */
export function getPermissionDetail(id) {
  return request({
    url: `/v1/admin/permissions/${id}`,
    method: 'get'
  })
}

/**
 * 更新权限
 * @param {string} id 权限ID
 * @param {Object} data 权限信息
 * @returns {Promise}
 */
export function updatePermission(id, data) {
  return request({
    url: `/v1/admin/permissions/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除权限
 * @param {string} id 权限ID
 * @returns {Promise}
 */
export function deletePermission(id) {
  return request({
    url: `/v1/admin/permissions/${id}`,
    method: 'delete'
  })
}

/**
 * 更新权限状态
 * @param {string} id 权限ID
 * @param {number} status 状态值
 * @returns {Promise}
 */
export function updatePermissionStatus(id, status) {
  return request({
    url: `/v1/admin/permissions/${id}/status`,
    method: 'patch',
    data: { status }
  })
}

/**
 * 获取权限角色
 * @param {string} id 权限ID
 * @returns {Promise}
 */
export function getPermissionRoles(id) {
  return request({
    url: `/v1/admin/permissions/${id}/roles`,
    method: 'get'
  })
}

/**
 * 批量更新权限
 * @param {Object} data 批量更新数据
 * @returns {Promise}
 */
export function batchUpdatePermissions(data) {
  return request({
    url: '/v1/admin/permissions/batch-update',
    method: 'post',
    data
  })
}

/**
 * 批量删除权限
 * @param {Object} data 批量删除数据
 * @returns {Promise}
 */
export function batchDeletePermissions(data) {
  return request({
    url: '/v1/admin/permissions/batch-delete',
    method: 'post',
    data
  })
} 