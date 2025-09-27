import request from '@/utils/request'

/**
 * 获取所有规则分类
 * @returns {Promise} 请求结果
 */
// 修改为分页获取分类
export function getCategories(params) {
  return request({
    url: '/v1/rule-categories',
    method: 'get',
    params
  })
}

/**
 * 获取启用的规则分类列表
 * @returns {Promise} 请求结果
 */
export function getEnabledCategories() {
  return request({
    url: '/v1/rule-categories/enabled',
    method: 'get'
  })
}

/**
 * 获取规则分类树
 * @returns {Promise} 请求结果
 */
export function getCategoryTree() {
  return request({
    url: '/v1/rule-categories',
    method: 'get'
  })
}

/**
 * 获取顶级分类
 * @returns {Promise} 请求结果
 */
export function getTopCategories() {
  return request({
    url: '/v1/rule-categories',
    method: 'get'
  })
}

/**
 * 根据父分类ID获取子分类
 * @param {Number} parentId 父分类ID
 * @returns {Promise} 请求结果
 */
export function getChildCategories(parentId) {
  return request({
    url: `/v1/rule-categories/${parentId}`,
    method: 'get'
  })
}

/**
 * 获取规则分类详情
 * @param {Number} id 分类ID
 * @returns {Promise} 请求结果
 */
export function getCategoryDetail(id) {
  return request({
    url: `/v1/rule-categories/${id}`,
    method: 'get'
  })
}

/**
 * 创建规则分类
 * @param {Object} data 分类数据
 * @returns {Promise} 请求结果
 */
export function createCategory(data) {
  return request({
    url: '/v1/rule-categories',
    method: 'post',
    data
  })
}

/**
 * 更新规则分类
 * @param {Number} id 分类ID
 * @param {Object} data 分类数据
 * @returns {Promise} 请求结果
 */
export function updateCategory(id, data) {
  return request({
    url: `/v1/rule-categories/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除规则分类
 * @param {Number} id 分类ID
 * @returns {Promise} 请求结果
 */
export function deleteCategory(id) {
  return request({
    url: `/v1/rule-categories/${id}`,
    method: 'delete'
  })
}

/**
 * 获取规则分类过滤配置
 * @returns {Promise} 请求结果
 */
export function getCategoryFilters() {
  return request({
    url: '/v1/rule-categories',
    method: 'get'
  })
}

/**
 * 保存规则分类过滤配置
 * @param {Object} data 过滤配置数据
 * @returns {Promise} 请求结果
 */
export function saveCategoryFilters(data) {
  return request({
    url: '/v1/rule-categories',
    method: 'post',
    data
  })
}

// 启用分类
export function enableCategory(id) {
  return request({
    url: `/v1/rule-categories/${id}/enable`,
    method: 'put'
  })
}

// 禁用分类
export function disableCategory(id) {
  return request({
    url: `/v1/rule-categories/${id}/disable`,
    method: 'put'
  })
}