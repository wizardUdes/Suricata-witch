<template>
  <div class="page-container">
    <!-- 页面标题区域 -->
    <div class="page-header">
      <div class="header-content">
        <h1 class="page-title">
          <el-icon class="title-icon"><Calendar /></el-icon>
          每日新增规则
        </h1>
        <p class="page-subtitle">审核和管理每日下载的新规则</p>
      </div>
    </div>

    <!-- 导航组件 -->
    <div class="nav-section">
      <RuleNav active="daily" />
    </div>

    <!-- 规则列表区域 -->
    <div class="table-container">
      <div class="table-header">
        <div class="header-left">
          <h3 class="table-title">
            <el-icon><List /></el-icon>
            规则列表
          </h3>
          <span class="section-subtitle">共 {{ total }} 条记录</span>
        </div>
        <div class="header-right">
          <el-button type="primary" @click="handleDownload" :loading="downloading" class="btn-gradient-primary">
            <el-icon><Download /></el-icon>
            下载最新规则
          </el-button>
        </div>
      </div>

      <!-- 搜索和筛选区域 -->
      <div class="filter-section">
        <el-row :gutter="16">
          <el-col :span="6">
            <el-select v-model="queryParams.status" placeholder="审核状态" clearable>
              <el-option label="待审核" :value="0">
                <span style="color: #909399">● 待审核</span>
              </el-option>
              <el-option label="已通过" :value="1">
                <span style="color: #67C23A">● 已通过</span>
              </el-option>
              <el-option label="已拒绝" :value="2">
                <span style="color: #F56C6C">● 已拒绝</span>
              </el-option>
            </el-select>
          </el-col>
          <el-col :span="6">
            <el-date-picker
              v-model="dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              value-format="yyyy-MM-dd"
              @change="handleDateChange"
              style="width: 100%"
            />
          </el-col>
          <el-col :span="6">
            <el-input 
              v-model="queryParams.keyword" 
              placeholder="规则消息关键词" 
              clearable
              @keyup.enter="handleSearch"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
          </el-col>
          <el-col :span="6">
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon>
              搜索
            </el-button>
            <el-button @click="resetQuery">
              <el-icon><RefreshRight /></el-icon>
              重置
            </el-button>
          </el-col>
        </el-row>
      </div>

      <!-- 批量操作区域 -->
      <div v-if="selectedRules.length > 0" class="batch-actions">
        <span class="batch-info">已选择 {{ selectedRules.length }} 条规则</span>
        <div class="batch-buttons">
          <el-button type="success" size="small" @click="handleBatchApprove">
            <el-icon><Check /></el-icon>
            批量通过
          </el-button>
          <el-button type="danger" size="small" @click="handleBatchReject">
            <el-icon><Close /></el-icon>
            批量拒绝
          </el-button>
        </div>
      </div>

      <!-- 表格内容 -->
      <div class="table-content">
        <el-table
          v-loading="loading"
          :data="ruleList"
          @selection-change="handleSelectionChange"
          style="width: 100%"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column label="SID" prop="sid" width="100" />
          <el-table-column label="规则描述" prop="message" show-overflow-tooltip />
          <el-table-column label="状态" width="100">
            <template #default="{row}">
              <el-tag v-if="row.status === 0" type="info">待审核</el-tag>
              <el-tag v-else-if="row.status === 1" type="success">已通过</el-tag>
              <el-tag v-else-if="row.status === 2" type="danger">已拒绝</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="下载日期" width="180">
            <template #default="{row}">
              {{ formatDate(row.download_date) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="250">
            <template #default="{row}">
              <el-button size="small" type="primary" @click="handleDetail(row)">详情</el-button>
              <el-button v-if="row.status === 0" size="small" type="success" @click="handleApprove(row)">通过</el-button>
              <el-button v-if="row.status === 0" size="small" type="danger" @click="handleReject(row)">拒绝</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <!-- 分页区域 -->
    <pagination
      v-show="total > 0"
      :total="total"
      :page="currentPage"
      :limit="queryParams.page_size"
      @pagination="handlePagination"
    />

    <!-- 规则详情对话框 -->
    <el-dialog v-model="detailVisible" title="规则详情" width="70%">
      <div v-if="currentRule">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="规则SID">{{ currentRule.sid }}</el-descriptions-item>
          <el-descriptions-item label="审核状态">
            <el-tag v-if="currentRule.status === 0" type="info">待审核</el-tag>
            <el-tag v-else-if="currentRule.status === 1" type="success">已通过</el-tag>
            <el-tag v-else-if="currentRule.status === 2" type="danger">已拒绝</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="规则消息" :span="2">{{ currentRule.message }}</el-descriptions-item>
          <el-descriptions-item label="下载日期">{{ formatDate(currentRule.download_date) }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ formatDate(currentRule.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="审核意见" :span="2" v-if="currentRule.review_comment">
            {{ currentRule.review_comment }}
          </el-descriptions-item>
          <el-descriptions-item label="审核时间" v-if="currentRule.reviewed_at">
            {{ formatDate(currentRule.reviewed_at) }}</el-descriptions-item>
        </el-descriptions>

        <div class="rule-content">
          <h3>规则内容：</h3>
          <pre>{{ currentRule.content }}</pre>
        </div>

        <div class="dialog-footer" v-if="currentRule.status === 0">
          <el-button type="success" @click="handleApprove(currentRule)">通过</el-button>
          <el-button type="danger" @click="handleReject(currentRule)">拒绝</el-button>
        </div>
      </div>
    </el-dialog>

    <!-- 审核对话框 -->
    <el-dialog v-model="reviewVisible" :title="reviewTitle" width="500px">
      <el-form :model="reviewForm" label-width="80px">
        <el-form-item label="审核意见">
          <el-input
            type="textarea"
            v-model="reviewForm.review_comment"
            :rows="4"
            placeholder="请输入审核意见（可选）"
          ></el-input>
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="reviewVisible = false">取消</el-button>
          <el-button type="primary" @click="submitReview">确认</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import {
  getDailyRules,
  getDailyRuleDetail,
  downloadDailyRules,
  reviewDailyRule,
  batchReviewDailyRules,
  addToRuleLibrary,
  batchAddToRuleLibrary
} from '@/api/dailyRules'
import { formatDate } from '@/utils/index'
import websocketService from '@/utils/websocket'
import RuleNav from '@/components/RuleNav/index.vue'
import Pagination from '@/components/Pagination/index.vue'

export default {
  name: 'DailyRules',
  components: {
    RuleNav,
    Pagination
  },
  data() {
    return {
      // 加载状态
      loading: false,
      downloading: false,
      
      // 规则列表数据
      ruleList: [],
      total: 0,
      currentPage: 1,
      
      // 查询参数
      queryParams: {
        page: 1,
        page_size: 10,
        status: null,
        start_date: null,
        end_date: null,
        keyword: null
      },
      dateRange: [],
      
      // 选中的规则
      selectedRules: [],
      
      // 详情对话框
      detailVisible: false,
      currentRule: null,
      
      // 审核对话框
      reviewVisible: false,
      reviewTitle: '',
      reviewForm: {
        id: null,
        ids: [],
        status: null,
        review_comment: ''
      },
      reviewCallback: null
    }
  },
  computed: {
    hasSelected() {
      return this.selectedRules.length > 0
    },
    hasApproved() {
      return this.selectedRules.some(rule => rule.status === 1)
    }
  },
  created() {
    this.getList()
    // 订阅规则下载状态消息
    this.subscribeRuleDownloadStatus()
  },
  methods: {
    formatDate,
    
    // 获取规则列表
    getList() {
      this.loading = true
      getDailyRules(this.queryParams).then(response => {
        const { data } = response
        this.ruleList = data.rules || []
        this.total = data.total || 0
        this.currentPage = this.queryParams.page
        this.loading = false
      }).catch(() => {
        this.loading = false
      })
    },
    
    // 处理日期变化
    handleDateChange(dates) {
      if (dates) {
        this.queryParams.start_date = dates[0]
        this.queryParams.end_date = dates[1]
      } else {
        this.queryParams.start_date = null
        this.queryParams.end_date = null
      }
    },
    
    // 搜索
    handleSearch() {
      this.queryParams.page = 1
      this.getList()
    },
    
    // 重置查询
    resetQuery() {
      this.dateRange = []
      this.queryParams = {
        page: 1,
        page_size: 10,
        status: null,
        start_date: null,
        end_date: null,
        keyword: null
      }
      this.getList()
    },
    
    // 处理分页变化
    handlePagination(paginationData) {
      this.queryParams.page = paginationData.page
      this.queryParams.page_size = paginationData.limit
      this.getList()
    },
    
    // 处理选择变化
    handleSelectionChange(selection) {
      this.selectedRules = selection
    },
    
    // 查看详情
    handleDetail(row) {
      this.currentRule = row
      this.detailVisible = true
    },
    
    // 下载最新规则
    handleDownload() {
      this.downloading = true
      downloadDailyRules().then(response => {
        const { message } = response
        this.$message.info(message || '规则下载任务已启动，请等待完成')
        // 下载状态和结果将通过WebSocket推送
      }).catch(() => {
        this.downloading = false
      })
    },
    
    // 订阅规则下载状态消息
    subscribeRuleDownloadStatus() {
      // 订阅规则下载状态主题
      websocketService.subscribe('/topic/rule-download', data => {
        console.log('收到规则下载状态消息:', data)
        
        // 处理不同状态的消息
        if (data.status === 'completed') {
          // 下载完成
          this.downloading = false
          this.$message.success(data.message || `成功下载并保存${data.data?.count || 0}条新规则`)
          // 刷新规则列表
          this.getList()
        } else if (data.status === 'error') {
          // 下载出错
          this.downloading = false
          this.$message.error(data.message || '下载规则失败')
        }
        // 'downloading'状态不需要特殊处理，保持loading状态即可
      })
    },
    
    // 审核通过
    handleApprove(row) {
      this.reviewForm.id = row.id
      this.reviewForm.ids = []
      this.reviewForm.status = 1
      this.reviewForm.review_comment = ''
      this.reviewTitle = '审核通过'
      this.reviewVisible = true
      this.reviewCallback = this.submitSingleReview
    },
    
    // 审核拒绝
    handleReject(row) {
      this.reviewForm.id = row.id
      this.reviewForm.ids = []
      this.reviewForm.status = 2
      this.reviewForm.review_comment = ''
      this.reviewTitle = '审核拒绝'
      this.reviewVisible = true
      this.reviewCallback = this.submitSingleReview
    },
    
    // 批量审核通过
    handleBatchApprove() {
      if (this.selectedRules.length === 0) {
        this.$message.warning('请选择要审核的规则')
        return
      }
      
      this.reviewForm.id = null
      this.reviewForm.ids = this.selectedRules.map(rule => rule.id)
      this.reviewForm.status = 1
      this.reviewForm.review_comment = ''
      this.reviewTitle = '批量审核通过'
      this.reviewVisible = true
      this.reviewCallback = this.submitBatchReview
    },
    
    // 批量审核拒绝
    handleBatchReject() {
      if (this.selectedRules.length === 0) {
        this.$message.warning('请选择要审核的规则')
        return
      }
      
      this.reviewForm.id = null
      this.reviewForm.ids = this.selectedRules.map(rule => rule.id)
      this.reviewForm.status = 2
      this.reviewForm.review_comment = ''
      this.reviewTitle = '批量审核拒绝'
      this.reviewVisible = true
      this.reviewCallback = this.submitBatchReview
    },
    
    // 提交单个审核
    submitSingleReview() {
      const data = {
        status: this.reviewForm.status,
        review_comment: this.reviewForm.review_comment
      }
      
      reviewDailyRule(this.reviewForm.id, data).then(response => {
        this.$message.success(response.message || '审核成功')
        this.reviewVisible = false
        // 如果审核通过，自动添加到规则库
        if (this.reviewForm.status === 1) {
          addToRuleLibrary(this.reviewForm.id).then(response => {
            this.$message.success('已自动添加到规则库')
          }).catch(error => {
            this.$message.error('添加到规则库失败：' + (error.message || '未知错误'))
          })
        }
        this.getList()
      }).catch(error => {
        this.$message.error('审核失败：' + (error.message || '未知错误'))
      })
    },
    
    // 提交批量审核
    submitBatchReview() {
      const data = {
        status: this.reviewForm.status,
        review_comment: this.reviewForm.review_comment
      }
      
      batchReviewDailyRules(this.reviewForm.ids, data).then(response => {
        this.$message.success(response.message || '批量审核成功')
        this.reviewVisible = false
        // 如果是批量通过，自动添加到规则库
        if (this.reviewForm.status === 1) {
          batchAddToRuleLibrary(this.reviewForm.ids).then(response => {
            this.$message.success(`已自动添加${response.data.success_count || response.data}条规则到规则库`)
          }).catch(error => {
            this.$message.error('批量添加到规则库失败：' + (error.message || '未知错误'))
          })
        }
        this.getList()
      }).catch(error => {
        this.$message.error('批量审核失败：' + (error.message || '未知错误'))
      })
    },
    
    // 提交审核
    submitReview() {
      if (this.reviewCallback) {
        this.reviewCallback()
      }
    }
  }
}
</script>

<style scoped>
.page-container {
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
  text-align: center;
}

.page-title {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  margin: 0 0 8px 0;
  font-size: 28px;
  font-weight: 600;
}

.title-icon {
  font-size: 32px;
}

.page-subtitle {
  margin: 0;
  font-size: 16px;
  color: #666;
}

.nav-section {
  margin-bottom: 20px;
}

.table-container {
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  margin-bottom: 20px;
}

.table-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px;
  border-bottom: 1px solid #f0f0f0;
}

.header-left {
  display: flex;
  align-items: baseline;
  gap: 12px;
}

.table-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  font-size: 18px;
  font-weight: 600;
}

.section-subtitle {
  font-size: 14px;
  color: #666;
}

.header-right {
  display: flex;
  gap: 12px;
}

.filter-section {
  padding: 20px;
  border-bottom: 1px solid #f0f0f0;
  background: #fafafa;
}

.batch-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  background: #f5f7fa;
  border-bottom: 1px solid #f0f0f0;
}

.batch-info {
  font-size: 14px;
  color: #666;
}

.batch-buttons {
  display: flex;
  gap: 8px;
}

.table-content {
  padding: 0;
}

.action-buttons {
  display: flex;
  gap: 8px;
  justify-content: center;
}

.rule-content {
  margin-top: 20px;
  border: 1px solid #ebeef5;
  padding: 15px;
  border-radius: 4px;
  background-color: #f8f8f8;
}

.rule-content pre {
  white-space: pre-wrap;
  word-wrap: break-word;
  font-family: monospace;
  margin: 0;
}

.dialog-footer {
  margin-top: 20px;
  text-align: right;
}

.btn-gradient-primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border: none;
  color: white;
}

.btn-gradient-primary:hover {
  background: linear-gradient(135deg, #5a6fd8 0%, #6a4190 100%);
}

.btn-gradient-success {
  background: linear-gradient(135deg, #2ecc71 0%, #27ae60 100%);
  border: none;
  color: white;
}

.btn-gradient-success:hover {
  background: linear-gradient(135deg, #27ae60 0%, #229954 100%);
}

.btn-gradient-danger {
  background: linear-gradient(135deg, #e74c3c 0%, #c0392b 100%);
  border: none;
  color: white;
}

.btn-gradient-danger:hover {
  background: linear-gradient(135deg, #c0392b 0%, #a93226 100%);
}
</style>