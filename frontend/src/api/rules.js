import request from '@/utils/request'

/**
 * 获取规则列表
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getRules(params) {
  return request({
    url: '/v1/rules',
    method: 'get',
    params
  })
}

/**
 * 获取规则详情
 * @param {Number} id 规则ID
 * @returns {Promise} 请求结果
 */
export function getRuleDetail(id) {
  return request({
    url: `/v1/rules/${id}`,
    method: 'get'
  })
}

/**
 * 根据SID获取规则
 * @param {Number} sid 规则SID
 * @returns {Promise} 请求结果
 */
export function getRuleBySid(sid) {
  return request({
    url: `/v1/rules/sid/${sid}`,
    method: 'get'
  })
}

/**
 * 创建规则
 * @param {Object} data 规则数据
 * @returns {Promise} 请求结果
 */
export function createRule(data) {
  return request({
    url: '/v1/rules',
    method: 'post',
    data
  })
}

/**
 * 更新规则
 * @param {Number} id 规则ID
 * @param {Object} data 规则数据
 * @returns {Promise} 请求结果
 */
export function updateRule(id, data) {
  return request({
    url: `/v1/rules/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除规则
 * @param {Number} id 规则ID
 * @returns {Promise} 请求结果
 */
export function deleteRule(id) {
  return request({
    url: `/v1/rules/${id}`,
    method: 'delete'
  })
}

/**
 * 启用规则
 * @param {Number} id 规则ID
 * @returns {Promise} 请求结果
 */
export function enableRule(id) {
  return request({
    url: `/v1/rules/${id}/enable`,
    method: 'put'
  })
}

/**
 * 禁用规则
 * @param {Number} id 规则ID
 * @returns {Promise} 请求结果
 */
export function disableRule(id) {
  return request({
    url: `/v1/rules/${id}/disable`,
    method: 'put'
  })
}

/**
 * 批量启用规则
 * @param {Array} ids 规则ID列表
 * @returns {Promise} 请求结果
 */
export function batchEnableRules(ids) {
  return request({
    url: '/v1/rules/batch-enable',
    method: 'put',
    data: ids
  })
}

/**
 * 批量禁用规则
 * @param {Array} ids 规则ID列表
 * @returns {Promise} 请求结果
 */
export function batchDisableRules(ids) {
  return request({
    url: '/v1/rules/batch-disable',
    method: 'put',
    data: ids
  })
}

/**
 * 获取规则分类列表
 * @returns {Promise} 请求结果
 */
export function getRuleCategories() {
  return request({
    url: '/v1/rule-categories/enabled',
    method: 'get'
  })
}

/**
 * 获取规则分类树
 * @returns {Promise} 请求结果
 */
export function getRuleCategoryTree() {
  return request({
    url: '/v1/rules/category-tree',
    method: 'get'
  })
}

/**
 * 导入规则
 * @param {Number} categoryId 分类ID
 * @param {String} content 规则内容
 * @returns {Promise} 请求结果
 */
export function importRules(categoryId, content) {
  return request({
    url: '/v1/rules/import',
    method: 'post',
    data: {
      categoryId: categoryId,
      content: content
    }
  })
}

/**
 * 导出规则
 * @param {Number} categoryId 分类ID（可选）
 * @returns {Promise} 请求结果
 */
export function exportRules(categoryId, enabled) {
  return request({
    url: '/v1/rules/export',
    method: 'get',
    params: { categoryId, enabled}
  })
}

/**
 * 规则下发
 * @param {Array} nodeIds 节点ID列表
 * @returns {Promise} 请求结果
 */
export function deployRules(nodeIds) {
  return request({
    url: '/v1/rules/deploy',
    method: 'post',
    data: nodeIds
  })
}

/**
 * 下发所有启用规则到指定节点（全量规则下发）
 * @param {Array} nodeIds 节点ID列表
 * @returns {Promise} 请求结果
 */
export function deployAllEnabledRules(nodeIds) {
  return request({
    url: '/v1/rules/deploy',
    method: 'post',
    data: nodeIds 
  })
}

  /**
   * 规则重载
   * @param {Array} nodeIds 节点ID列表
   * @returns {Promise} 请求结果  
   */
  export function reloadRules(nodeIds) {
    return request({
      url: '/v1/rules/reload',
      method: 'post',
      data: nodeIds
    })
  }
  /**
 * 获取规则统计信息
 * @returns {Promise} 请求结果
 */
export function getRuleStatistics() {
  return request({
    url: '/v1/rules/statistics',
    method: 'get'
  })
}
