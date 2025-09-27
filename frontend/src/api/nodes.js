import request from '@/utils/request'

/**
 * 获取节点列表
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getNodes(params) {
  return request({
    url: '/v1/nodes',
    method: 'get',
    params
  })
}

/**
 * 获取节点详情
 * @param {Number} id 节点ID
 * @returns {Promise} 请求结果
 */
export function getNodeDetail(id) {
  return request({
    url: `/v1/nodes/${id}`,
    method: 'get'
  })
}

/**
 * 创建节点
 * @param {Object} data 节点数据
 * @returns {Promise} 请求结果
 */
export function createNode(data) {
  return request({
    url: '/v1/nodes',
    method: 'post',
    data
  })
}

/**
 * 更新节点
 * @param {Number} id 节点ID
 * @param {Object} data 节点数据
 * @returns {Promise} 请求结果
 */
export function updateNode(id, data) {
  return request({
    url: `/v1/nodes/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除节点
 * @param {Number} id 节点ID
 * @returns {Promise} 请求结果
 */
export function deleteNode(id) {
  return request({
    url: `/v1/nodes/${id}`,
    method: 'delete'
  })
}

/**
 * 更新节点状态
 * @param {Number} id 节点ID
 * @param {Number} status 状态码 (0-离线, 1-在线, 2-异常)
 * @returns {Promise} 请求结果
 */
export function updateNodeStatus(id, status) {
  return request({
    url: `/v1/nodes/${id}/status`,
    method: 'put',
    data: { status }
  })
}

/**
 * 获取节点统计信息
 * @returns {Promise} 请求结果
 */
export function getNodeStatistics() {
  return request({
    url: '/v1/nodes/statistics',
    method: 'get'
  })
}

/**
 * 检查节点健康状态
 * @returns {Promise} 请求结果
 */
export function checkNodesHealth() {
  return request({
    url: '/v1/nodes/health-check',
    method: 'post'
  })
}

/**
 * 重启节点服务
 * @param {Number} id 节点ID
 * @returns {Promise} 请求结果
 */
export function restartNodeService(id) {
  return request({
    url: `/v1/nodes/${id}/restart`,
    method: 'get'
  })
}

/**
 * 获取节点性能统计数据
 * @param {Number} id 节点ID
 * @param {String} period 时间段（hour, day, week, month）
 * @returns {Promise} 请求结果
 */
export function getNodeStats(id, period = 'hour') {
  return request({
    url: `/v1/nodes/${id}/stats`,
    method: 'get',
    params: { period }
  })
}

/**
 * 更新节点配置
 * @param {Number} id 节点ID
 * @param {String} configContent 配置内容
 * @returns {Promise} 请求结果
 */
export function updateNodeConfig(id, configContent) {
  return request({
    url: `/v1/nodes/${id}/config`,
    method: 'post',
    data: configContent
  })
}

/**
 * 获取节点配置
 * @param {Number} Id 节点ID
 * @returns {Promise} 请求结果
 */
export function getNodeConfig(Id) {
  return request({
    url: `/v1/nodes/${Id}/config?type=suricata`,
    method: 'get'
  })

}