import request from '@/utils/request'

/**
 * 获取告警列表
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getAlerts(params) {
  return request({
    url: '/v1/alerts',
    method: 'get',
    params
  })
}

/**
 * 获取告警详情
 * @param {String} id 告警ID
 * @returns {Promise} 请求结果
 */
export function getAlertDetail(id) {
  return request({
    url: `/v1/alerts/${id}`,
    method: 'get'
  })
}

/**
 * 处理告警
 * @param {String} id 告警ID
 * @param {Object} data 处理信息
 * @returns {Promise} 请求结果
 */
export function handleAlert(id, data) {
  return request({
    url: `/v1/alerts/${id}/status`,
    method: 'put',
    data
  })
}

/**
 * 批量处理告警
 * @param {Array} ids 告警ID列表
 * @param {Object} data 处理信息
 * @returns {Promise} 请求结果
 */
export function batchHandleAlerts(ids, data) {
  return request({
    url: '/v1/alerts/batch-handle',
    method: 'put',
    data: {
      ids,
      ...data
    }
  })
}

/**
 * 获取告警统计信息
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getAlertStatistics(params) {
  return request({
    url: '/v1/alerts/statistics',
    method: 'get',
    params
  })
}

/**
 * 获取告警趋势数据
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getAlertTrend(params) {
  return request({
    url: '/v1/alerts/trend',
    method: 'get',
    params
  })
}

/**
 * 获取告警来源IP统计
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getAlertSourceIpStats(params) {
  return request({
    url: '/v1/alerts/source-ip-stats',
    method: 'get',
    params
  })
}

/**
 * 获取告警目标IP统计
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getAlertDestIpStats(params) {
  return request({
    url: '/v1/alerts/dest-ip-stats',
    method: 'get',
    params
  })
}

/**
 * 获取告警类型统计
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getAlertCategoryStats(params) {
  return request({
    url: '/v1/alerts/category-stats',
    method: 'get',
    params
  })
}

/**
 * 导出告警数据
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function exportAlerts(params) {
  return request({
    url: '/v1/alerts/export',
    method: 'get',
    params,
    responseType: 'blob'
  })
}

/**
 * 查询威胁情报
 * @param {String} ioc 威胁指标值
 * @param {String} iocType 威胁指标类型 (ip, domain, hash, url)
 * @returns {Promise} 请求结果
 */
export function queryThreatIntel(ioc, iocType = 'ip') {
  return request({
    url: '/v1/threat-intel/check',
    method: 'post',
    data: {
      ioc,
      ioc_type: iocType
    }
  })
}