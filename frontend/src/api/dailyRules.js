import request from '@/utils/request'

/**
 * 获取每日新增规则列表
 * @param {Object} params 查询参数
 * @returns {Promise} 请求结果
 */
export function getDailyRules(params) {
  return request({
    url: '/v1/daily-rules',
    method: 'get',
    params
  })
}

/**
 * 获取每日新增规则详情
 * @param {String} id 规则ID
 * @returns {Promise} 请求结果
 */
export function getDailyRuleDetail(id) {
  return request({
    url: `/v1/daily-rules/${id}`,
    method: 'get'
  })
}

/**
 * 手动触发规则下载和比对
 * @returns {Promise} 请求结果
 */
export function downloadDailyRules() {
  return request({
    url: '/v1/daily-rules/download',
    method: 'post',
    timeout: 60000
  })
}

/**
 * 审核规则
 * @param {String} id 规则ID
 * @param {Object} data 审核数据 { status: number, review_comment?: string }
 * @returns {Promise} 请求结果
 */
export function reviewDailyRule(id, data) {
  return request({
    url: `/v1/daily-rules/${id}/review`,
    method: 'put',
    data
  })
}

/**
 * 批量审核规则
 * @param {Array} ids 规则ID列表
 * @param {Object} data 审核数据 { status: number, review_comment?: string }
 * @returns {Promise} 请求结果
 */
export function batchReviewDailyRules(ids, data) {
  return request({
    url: '/v1/daily-rules/batch-review',
    method: 'put',
    data: {
      rule_ids: ids,
      ...data
    }
  })
}

/**
 * 将规则添加到规则库
 * @param {String} id 规则ID
 * @returns {Promise} 请求结果
 */
export function addToRuleLibrary(id) {
  return request({
    url: `/v1/daily-rules/${id}/add-to-library`,
    method: 'post'
  })
}

/**
 * 批量将规则添加到规则库
 * @param {Array} ids 规则ID列表
 * @returns {Promise} 请求结果
 */
export function batchAddToRuleLibrary(ids) {
  return request({
    url: '/v1/daily-rules/batch-add-to-library',
    method: 'post',
    data: {
      rule_ids: ids
    }
  })
}