import request from '@/utils/request'

/**
 * 获取统一白名单列表
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getWhitelist(params) {
  return request({
    url: '/v1/whitelist',
    method: 'get',
    params
  })
}

/**
 * 创建白名单
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function createWhitelist(data) {
  return request({
    url: '/v1/whitelist',
    method: 'post',
    data
  })
}

/**
 * 更新白名单
 * @param {String} id 白名单ID
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function updateWhitelist(id, data) {
  return request({
    url: `/v1/whitelist/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除白名单
 * @param {String} id 白名单ID
 * @returns {Promise} 请求结果
 */
export function deleteWhitelist(id) {
  return request({
    url: `/v1/whitelist/${id}`,
    method: 'delete'
  })
}

// ===== 以下为兼容性保留的旧接口 =====

/**
 * 获取IP白名单列表
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getIpWhitelist(params) {
  return request({
    url: '/v1/whitelist/ip',
    method: 'get',
    params
  })
}

/**
 * 获取IP白名单详情
 * @param {Number} id 白名单ID
 * @returns {Promise} 请求结果
 */
export function getIpWhitelistDetail(id) {
  return request({
    url: `/v1/whitelist/ip/${id}`,
    method: 'get'
  })
}

/**
 * 创建IP白名单
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function createIpWhitelist(data) {
  return request({
    url: '/v1/whitelist/ip',
    method: 'post',
    data
  })
}

/**
 * 更新IP白名单
 * @param {Number} id 白名单ID
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function updateIpWhitelist(id, data) {
  return request({
    url: `/v1/whitelist/ip/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除IP白名单
 * @param {Number} id 白名单ID
 * @returns {Promise} 请求结果
 */
export function deleteIpWhitelist(id) {
  return request({
    url: `/v1/whitelist/ip/${id}`,
    method: 'delete'
  })
}

/**
 * 获取SID白名单列表
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getSidWhitelist(params) {
  return request({
    url: '/v1/whitelist/sid',
    method: 'get',
    params
  })
}

/**
 * 获取SID白名单详情
 * @param {Number} id 白名单ID
 * @returns {Promise} 请求结果
 */
export function getSidWhitelistDetail(id) {
  return request({
    url: `/v1/whitelist/sid/${id}`,
    method: 'get'
  })
}

/**
 * 创建SID白名单
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function createSidWhitelist(data) {
  return request({
    url: '/v1/whitelist/sid',
    method: 'post',
    data
  })
}

/**
 * 更新SID白名单
 * @param {Number} id 白名单ID
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function updateSidWhitelist(id, data) {
  return request({
    url: `/v1/whitelist/sid/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除SID白名单
 * @param {Number} id 白名单ID
 * @returns {Promise} 请求结果
 */
export function deleteSidWhitelist(id) {
  return request({
    url: `/v1/whitelist/sid/${id}`,
    method: 'delete'
  })
}

/**
 * 添加IP-SID关联
 */
export function addIpSidWhitelist(ipValue, sidValue, data) {
  return request({
    url: `/v1/whitelist/ip/${ipValue}/sid/${sidValue}`,
    method: 'post',
    data
  })
}

/**
 * 删除IP-SID关联
 */
export function deleteIpSidWhitelist(ipValue, sidValue) {
  return request({
    url: `/v1/whitelist/ip/${ipValue}/sid/${sidValue}`,
    method: 'delete'
  })
}

/**
 * 获取IP关联的SID列表
 */
export function getIpSidList(ipValue) {
  return request({
    url: `/v1/whitelist/ip/${ipValue}/sids`,
    method: 'get'
  })
}

// UID白名单管理
/**
 * 获取UID白名单列表
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getUidWhitelist(params) {
  return request({
    url: '/v1/whitelist',
    method: 'get',
    params: { ...params, type: 4 } // UID白名单类型为4
  })
}

/**
 * 创建UID白名单
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function createUidWhitelist(data) {
  return request({
    url: '/v1/whitelist',
    method: 'post',
    data: {
      type: 4, // UID白名单类型
      value: data.uid,
      description: data.description,
      expires_at: data.expireTime,
      status: data.status
    }
  })
}

/**
 * 更新UID白名单
 * @param {Number} id 白名单ID
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function updateUidWhitelist(id, data) {
  return request({
    url: `/v1/whitelist/${id}`,
    method: 'put',
    data: {
      type: 4, // UID白名单类型
      value: data.uid,
      description: data.description,
      expires_at: data.expireTime,
      status: data.status
    }
  })
}

/**
 * 删除UID白名单
 * @param {Number} id 白名单ID
 * @returns {Promise} 请求结果
 */
export function deleteUidWhitelist(id) {
  return request({
    url: `/v1/whitelist/${id}`,
    method: 'delete'
  })
}

// 域名白名单管理
/**
 * 获取域名白名单列表
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getDomainWhitelist(params) {
  return request({
    url: '/v1/whitelist',
    method: 'get',
    params: { ...params, type: 5 } // 域名白名单类型为5
  })
}

/**
 * 创建域名白名单
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function createDomainWhitelist(data) {
  return request({
    url: '/v1/whitelist',
    method: 'post',
    data: {
      type: 5, // 域名白名单类型
      value: data.domain,
      description: data.description,
      expires_at: data.expireTime,
      status: data.status
    }
  })
}

/**
 * 更新域名白名单
 * @param {Number} id 白名单ID
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function updateDomainWhitelist(id, data) {
  return request({
    url: `/v1/whitelist/${id}`,
    method: 'put',
    data: {
      type: 5, // 域名白名单类型
      value: data.domain,
      description: data.description,
      expires_at: data.expireTime,
      status: data.status
    }
  })
}

/**
 * 删除域名白名单
 * @param {Number} id 白名单ID
 * @returns {Promise} 请求结果
 */
export function deleteDomainWhitelist(id) {
  return request({
    url: `/v1/whitelist/${id}`,
    method: 'delete'
  })
}

// URL白名单管理
/**
 * 获取URL白名单列表
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getUrlWhitelist(params) {
  return request({
    url: '/v1/whitelist',
    method: 'get',
    params: { ...params, type: 6 } // URL白名单类型为6
  })
}

/**
 * 创建URL白名单
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function createUrlWhitelist(data) {
  return request({
    url: '/v1/whitelist',
    method: 'post',
    data: {
      type: 6, // URL白名单类型
      value: data.url,
      description: data.description,
      expires_at: data.expireTime,
      status: data.status
    }
  })
}

/**
 * 更新URL白名单
 * @param {Number} id 白名单ID
 * @param {Object} data 白名单数据
 * @returns {Promise} 请求结果
 */
export function updateUrlWhitelist(id, data) {
  return request({
    url: `/v1/whitelist/${id}`,
    method: 'put',
    data: {
      type: 6, // URL白名单类型
      value: data.url,
      description: data.description,
      expires_at: data.expireTime,
      status: data.status
    }
  })
}

/**
 * 删除URL白名单
 * @param {Number} id 白名单ID
 * @returns {Promise} 请求结果
 */
export function deleteUrlWhitelist(id) {
  return request({
    url: `/v1/whitelist/${id}`,
    method: 'delete'
  })
}