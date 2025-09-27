import request from '@/utils/request'

/**
 * 获取仪表板统计数据
 * @returns {Promise} 请求结果
 */
export function getDashboardStats() {
  return request({
    url: '/v1/dashboard/overview',
    method: 'get'
  })
}

/**
 * 获取告警趋势数据
 * @param {String} timeRange 时间范围
 * @returns {Promise} 请求结果
 */
export function getAlertTrend(timeRange = '7d') {
  return request({
    url: '/v1/dashboard/trends',
    method: 'get',
    params: { time_range: timeRange }
  })
}

/**
 * 获取告警类型分布数据
 * @returns {Promise} 请求结果
 */
export function getThreatLandscape() {
  return request({
    url: '/v1/dashboard/threats',
    method: 'get'
  })
}

/**
 * 获取最新告警列表
 * @param {Number} limit 限制数量
 * @returns {Promise} 请求结果
 */
export function getLatestAlerts(limit = 10) {
  return request({
    url: '/v1/alerts',
    method: 'get',
    params: { limit }
  })
}