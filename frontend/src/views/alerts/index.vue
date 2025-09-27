<template>
  <div class="page-container">
    <!-- 页面标题区域 -->
    <div class="page-header">
      <div class="header-content">
        <h1 class="page-title">
          <el-icon class="title-icon"><Warning /></el-icon>
          告警管理
        </h1>
        <p class="page-subtitle">实时监控和处理系统安全告警</p>
      </div>
      <div class="header-actions">
        <el-button type="primary" :loading="listLoading" @click="getList">
          <el-icon><RefreshRight /></el-icon>
          刷新数据
        </el-button>
      </div>
    </div>

    <!-- 搜索和操作区域 -->
    <div class="filter-container">
      <el-date-picker
        v-model="listQuery.timeRange"
        type="daterange"
        range-separator="至"
        start-placeholder="开始日期"
        end-placeholder="结束日期"
        value-format="yyyy-MM-dd"
        class="filter-item"
        style="width: 300px"
      />
      <el-input v-model="listQuery.sourceIp" placeholder="源IP" style="width: 150px" class="filter-item" @keyup.enter="handleFilter" />
      <el-input v-model="listQuery.destIp" placeholder="目标IP" style="width: 150px" class="filter-item" @keyup.enter="handleFilter" />
      <el-select v-model="listQuery.status" placeholder="处理状态" clearable style="width: 120px" class="filter-item">
        <el-option label="未处理" :value="0" />
        <el-option label="已处理" :value="1" />
        <el-option label="已忽略" :value="2" />
      </el-select>
      <el-button class="filter-item btn-gradient-primary" @click="handleFilter">
        <el-icon><Search /></el-icon>
        搜索
      </el-button>
      <el-button class="filter-item btn-gradient-success" @click="handleBatchHandle">
        <el-icon><Check /></el-icon>
        批量处理
      </el-button>
      <el-button class="filter-item btn-gradient-warning" @click="handleExport">
        <el-icon><Download /></el-icon>
        导出数据
      </el-button>
    </div>

    <!-- 表格区域 -->
    <div class="table-container">
      <div class="table-header">
        <h3 class="table-title">
          <el-icon><List /></el-icon>
          告警列表
        </h3>
        <span class="section-subtitle">共 {{ total }} 条记录</span>
      </div>
      <el-table
        v-loading="listLoading"
        :data="list"
        element-loading-text="加载中..."
        fit
        highlight-current-row
        style="width: 100%"
        @selection-change="handleSelectionChange"
      >
      <el-table-column type="selection" width="55" align="center" />
      <el-table-column label="告警ID" prop="id" align="center" width="80" :show-overflow-tooltip="true" />
      <el-table-column label="告警时间" align="center" width="160">
        <template #default="{row}">
          <span>{{ formatDate(row.timestamp) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="规则SID" prop="sid" align="center" width="100" />
      <el-table-column label="告警消息" prop="message" min-width="200" :show-overflow-tooltip="true" />
      <el-table-column label="源IP" prop="source_ip" align="center" width="140" />
      <el-table-column label="目标IP" prop="destination_ip" align="center" width="140" />
      <el-table-column label="协议" prop="protocol" align="center" width="80" />
      <el-table-column label="严重程度" align="center" width="100">
        <template #default="{row}">
          <el-tag :type="getSeverityType(row.severity)">
            {{ getSeverityText(row.severity) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="状态" align="center" width="100">
        <template #default="{row}">
          <el-tag :type="getStatusType(row.status)">
            {{ getStatusText(row.status) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" align="center" width="200" class-name="small-padding fixed-width">
        <template #default="{row}">
          <el-button type="primary" size="small" @click="handleDetail(row)">详情</el-button>
          <el-button type="warning" size="small" @click="handleThreatIntel(row)">威胁情报</el-button>
          <el-button v-if="row.status === 0" type="success" size="small" @click="handleProcess(row)">处理</el-button>
          <el-button v-if="row.status === 0" type="info" size="small" @click="handleIgnore(row)">忽略</el-button>
        </template>
      </el-table-column>
    </el-table>
    </div>

    <!-- 分页区域 -->
    <pagination
      v-show="total > 0"
      :total="total"
      :page="listQuery.page"
      :limit="listQuery.size"
      @pagination="handlePagination"
    />

    <!-- 告警详情对话框 -->
    <el-dialog title="告警详情" v-model="detailDialogVisible" width="70%">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="告警ID">{{ detail.id }}</el-descriptions-item>
        <el-descriptions-item label="告警时间">{{ formatDate(detail.timestamp) }}</el-descriptions-item>
        <el-descriptions-item label="规则SID">{{ detail.sid }}</el-descriptions-item>
        <el-descriptions-item label="规则分类">{{ detail.alert_type }}</el-descriptions-item>
        <el-descriptions-item label="告警消息">{{ detail.message }}</el-descriptions-item>
        <el-descriptions-item label="严重程度">
          <el-tag :type="getSeverityType(detail.severity)">{{ getSeverityText(detail.severity) }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="源IP">{{ detail.source_ip }}</el-descriptions-item>
        <el-descriptions-item label="源端口">{{ detail.src_port }}</el-descriptions-item>
        <el-descriptions-item label="目标IP">{{ detail.destination_ip }}</el-descriptions-item>
        <el-descriptions-item label="目标端口">{{ detail.details && detail.details.port }}</el-descriptions-item>
        <el-descriptions-item label="传输协议">{{ detail.details && detail.details.protocol }}</el-descriptions-item>
        <el-descriptions-item label="应用协议">{{ detail.app_protocol }}</el-descriptions-item>
        <el-descriptions-item label="动作" v-if="detail.action">{{ detail.action }}</el-descriptions-item>
        <el-descriptions-item label="状态" v-if="detail.status !== undefined">
          <el-tag :type="getStatusType(detail.status)">{{ getStatusText(detail.status) }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="处理人" :span="2" v-if="detail.handler">{{ detail.handler }}</el-descriptions-item>
        <el-descriptions-item label="处理时间" :span="2" v-if="detail.handleTime">{{ formatDate(detail.handleTime) }}</el-descriptions-item>
        <el-descriptions-item label="处理备注" :span="2" v-if="detail.handleNote">{{ detail.handleNote }}</el-descriptions-item>
      </el-descriptions>
      <div v-if="detail.http_info" class="packet-data" style="margin-top: 16px">
        <h3>HTTP 详情</h3>
        <pre>{{ formatJSON(detail.http_info) }}</pre>
      </div>
    </el-dialog>

    <!-- 处理告警对话框 -->
    <el-dialog :title="batchProcess ? '批量处理告警' : '处理告警'" v-model:visible="processDialogVisible" width="50%">
      <el-form ref="processForm" :model="processForm" label-position="left" label-width="100px">
        <el-form-item label="处理备注" prop="note">
          <el-input v-model="processForm.note" type="textarea" :rows="4" placeholder="请输入处理备注" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="processDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitProcess">确认</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 威胁情报查询对话框 -->
    <el-dialog title="威胁情报查询" v-model="threatIntelVisible" width="80%">
      <div class="threat-intel-container">
        <div class="query-section">
          <el-form :model="threatIntelForm" label-width="120px" inline>
            <el-form-item label="查询IP地址">
              <el-input v-model="threatIntelForm.ip" placeholder="请输入IP地址" style="width: 200px" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="queryThreatIntel" :loading="threatIntelLoading">
                <el-icon><Search /></el-icon>
                查询
              </el-button>
            </el-form-item>
          </el-form>
        </div>
        
        <div v-if="threatIntelResult" class="result-section">
          <el-divider content-position="left">查询结果</el-divider>
          
          <!-- OTX 结果 -->
          <div v-if="threatIntelResult.otx" class="intel-source">
            <h4>AlienVault OTX 情报</h4>
            <el-descriptions :column="2" border>
              <el-descriptions-item label="IP地址">{{ threatIntelResult.otx.ip }}</el-descriptions-item>
              <el-descriptions-item label="国家">{{ threatIntelResult.otx.country_name || '未知' }}</el-descriptions-item>
              <el-descriptions-item label="城市">{{ threatIntelResult.otx.city || '未知' }}</el-descriptions-item>
              <el-descriptions-item label="地区">{{ threatIntelResult.otx.region || '未知' }}</el-descriptions-item>
              <el-descriptions-item label="ASN">{{ threatIntelResult.otx.asn || '未知' }}</el-descriptions-item>
              <el-descriptions-item label="威胁分数">{{ threatIntelResult.otx.threat_score || '未知' }}</el-descriptions-item>
              <el-descriptions-item label="坐标">{{ threatIntelResult.otx.latitude && threatIntelResult.otx.longitude ? `${threatIntelResult.otx.latitude}, ${threatIntelResult.otx.longitude}` : '未知' }}</el-descriptions-item>
              <el-descriptions-item label="Pulse数量">{{ threatIntelResult.otx.pulse_count || '0' }}</el-descriptions-item>
              <el-descriptions-item label="Indicator" v-if="threatIntelResult.otx.indicator">{{ threatIntelResult.otx.indicator }}</el-descriptions-item>
              <el-descriptions-item label="类型" v-if="threatIntelResult.otx.type">{{ threatIntelResult.otx.type }}</el-descriptions-item>
            </el-descriptions>
            
            <!-- 标签 -->
            <div v-if="threatIntelResult.otx.tags && threatIntelResult.otx.tags.length > 0" class="threat-tags">
              <h5>标签</h5>
              <div class="tags-container">
                <el-tag v-for="tag in threatIntelResult.otx.tags" :key="tag" type="danger" size="small" style="margin: 2px">
                  {{ tag }}
                </el-tag>
              </div>
            </div>

            <!-- 地理位置信息 -->
            <div v-if="threatIntelResult.otx.latitude && threatIntelResult.otx.longitude" class="geo-info">
              <h5>地理位置详情</h5>
              <p><strong>坐标:</strong> {{ threatIntelResult.otx.latitude }}, {{ threatIntelResult.otx.longitude }}</p>
              <p><strong>国家代码:</strong> {{ threatIntelResult.otx.country_code || '未知' }}</p>
              <p><strong>Pulse数量:</strong> {{ threatIntelResult.otx.pulse_count || '0' }} (表示该IP在威胁情报中的活跃程度)</p>
            </div>

            <!-- 脉冲列表 -->
            <div v-if="threatIntelResult.otx.pulses && threatIntelResult.otx.pulses.length > 0" class="malware-info">
              <h5>脉冲列表</h5>
              <el-table :data="threatIntelResult.otx.pulses" size="small" border>
                <el-table-column label="名称" prop="name" />
                <el-table-column label="标签">
                  <template #default="{row}">
                    <el-tag v-for="t in row.tags" :key="t" size="small" style="margin:2px">{{ t }}</el-tag>
                  </template>
                </el-table-column>
                <el-table-column label="创建时间" prop="created" />
                <el-table-column label="修改时间" prop="modified" />
                <el-table-column label="公开" prop="public" />
              </el-table>
            </div>
            
            <!-- 威胁标签 -->
            <div v-if="threatIntelResult.otx.tags && threatIntelResult.otx.tags.length > 0" class="threat-tags">
              <h5>威胁标签</h5>
              <div class="tags-container">
                <el-tag v-for="tag in threatIntelResult.otx.tags" :key="tag" type="danger" size="small" style="margin: 2px">
                  {{ tag }}
                </el-tag>
              </div>
            </div>
          </div>
          
          <!-- 其他情报源结果可以在这里扩展 -->
        </div>
        
        <div v-if="threatIntelError" class="error-section">
          <el-alert :title="threatIntelError" type="error" show-icon />
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import { getAlerts, getAlertDetail, handleAlert, batchHandleAlerts, exportAlerts, queryThreatIntel } from '@/api/alerts'
import Pagination from '@/components/Pagination/index.vue'
import { formatDate } from '@/utils'

export default {
  name: 'AlertList',
  components: { Pagination },
  data() {
    return {
      list: null,
      total: 0,
      listLoading: true,
      listQuery: {
        page: 1,
        size: 10,
        timeRange: [],
        sourceIp: '',
        destIp: '',
        status: undefined
      },
      selectedRows: [],
      detail: {},
      detailDialogVisible: false,
      processDialogVisible: false,
      batchProcess: false,
      processForm: {
        id: undefined,
        ids: [],
        status: 1, // 1-已处理
        note: ''
      },
      // 威胁情报相关
      threatIntelVisible: false,
      threatIntelLoading: false,
      threatIntelForm: {
        ip: ''
      },
      threatIntelResult: null,
      threatIntelError: null
    }
  },
  created() {
    this.getList()
  },
  methods: {
    formatDate,
    formatJSON(val) {
      try {
        return typeof val === 'string' ? JSON.stringify(JSON.parse(val), null, 2) : JSON.stringify(val, null, 2)
      } catch (e) {
        return String(val)
      }
    },
    getList() {
      this.listLoading = true
      
      // 处理时间范围参数
      const params = { ...this.listQuery }
      if (params.timeRange && params.timeRange.length === 2) {
        params.startTime = params.timeRange[0]
        params.endTime = params.timeRange[1]
      }
      delete params.timeRange
      
      getAlerts(params).then(response => {
        this.list = response.data.records
        this.total = response.data.total
        this.listLoading = false
      })
    },
    getSeverityText(severity) {
      const severityMap = {
        1: '低',
        2: '中',
        3: '高',
        4: '严重'
      }
      return severityMap[severity] || '未知'
    },
    getSeverityType(severity) {
      const severityTypeMap = {
        1: 'info',
        2: 'warning',
        3: 'danger',
        4: 'danger'
      }
      return severityTypeMap[severity] || ''
    },
    getStatusText(status) {
      const statusMap = {
        0: '未处理',
        1: '已处理',
        2: '已忽略'
      }
      return statusMap[status] || '未知'
    },
    getStatusType(status) {
      const statusTypeMap = {
        0: 'danger',
        1: 'success',
        2: 'info'
      }
      return statusTypeMap[status] || ''
    },
    handleFilter() {
      this.listQuery.page = 1
      this.getList()
    },
    handlePagination(pagination) {
      this.listQuery.page = pagination.page
      this.listQuery.size = pagination.limit
      this.getList()
    },
    handleSelectionChange(val) {
      this.selectedRows = val
    },
    handleDetail(row) {
      getAlertDetail(row.id).then(response => {
        this.detail = response.data
        this.detailDialogVisible = true
      })
    },
    handleThreatIntel(row) {
      // 自动填充源IP或目标IP
      this.threatIntelForm.ip = row.source_ip || row.destination_ip || ''
      this.threatIntelVisible = true
      this.threatIntelResult = null
      this.threatIntelError = null
    },
    handleProcess(row) {
      this.batchProcess = false
      this.processForm = {
        id: row.id,
        ids: [],
        status: 1,
        note: ''
      }
      this.processDialogVisible = true
    },
    handleIgnore(row) {
      this.$confirm('确认将该告警标记为已忽略吗?', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        handleAlert(row.id, { status: 2, note: '已忽略' }).then(() => {
          this.$notify({
            title: '成功',
            message: '操作成功',
            type: 'success',
            duration: 2000
          })
          this.getList()
        })
      })
    },
    handleBatchHandle() {
      if (this.selectedRows.length === 0) {
        this.$message({
          message: '请选择要处理的告警',
          type: 'warning'
        })
        return
      }
      this.batchProcess = true
      this.processForm = {
        id: undefined,
        ids: this.selectedRows.map(row => row.id),
        status: 1,
        note: ''
      }
      this.processDialogVisible = true
    },
    submitProcess() {
      if (this.batchProcess) {
        batchHandleAlerts(this.processForm.ids, {
          status: this.processForm.status,
          note: this.processForm.note
        }).then(() => {
          this.processDialogVisible = false
          this.$notify({
            title: '成功',
            message: '批量处理成功',
            type: 'success',
            duration: 2000
          })
          this.getList()
        })
      } else {
        handleAlert(this.processForm.id, {
          status: this.processForm.status,
          note: this.processForm.note
        }).then(() => {
          this.processDialogVisible = false
          this.$notify({
            title: '成功',
            message: '处理成功',
            type: 'success',
            duration: 2000
          })
          this.getList()
        })
      }
    },
    handleExport() {
      // 处理时间范围参数
      const params = { ...this.listQuery }
      if (params.timeRange && params.timeRange.length === 2) {
        params.startTime = params.timeRange[0]
        params.endTime = params.timeRange[1]
      }
      delete params.timeRange
      delete params.page
      delete params.size
      
      exportAlerts(params).then(response => {
        const blob = new Blob([response.data], { type: 'text/csv' })
        const link = document.createElement('a')
        link.href = URL.createObjectURL(blob)
        link.download = '告警数据导出.csv'
        link.click()
        URL.revokeObjectURL(link.href)
      })
    },
    queryThreatIntel() {
      if (!this.threatIntelForm.ip) {
        this.$message({
          message: '请输入IP地址',
          type: 'warning'
        })
        return
      }
      
      this.threatIntelLoading = true
      this.threatIntelError = null
      this.threatIntelResult = null
      
      // 调用后端威胁情报API
      queryThreatIntel(this.threatIntelForm.ip, 'ip').then(response => {
        this.threatIntelLoading = false
        if (response.code === 0) {
          const result = response.data.result
          
          // 构建OTX格式的结果（适配后端新增的 tags 与 pulses 等字段）
          this.threatIntelResult = {
            otx: {
              ip: this.threatIntelForm.ip,
              country_name: result.metadata?.country_name || '未知',
              city: result.metadata?.city || '未知',
              region: result.metadata?.region || '未知',
              asn: result.metadata?.asn || '未知',
              threat_score: result.score?.toString() || '0',
              latitude: result.metadata?.latitude || null,
              longitude: result.metadata?.longitude || null,
              pulse_count: result.metadata?.pulse_count || 0,
              indicator: result.metadata?.indicator || '',
              type: result.metadata?.type || '',
              pulses: result.metadata?.pulses || [],
              tags: (result.tags && result.tags.length ? result.tags : (result.categories || []))
            }
          }
        } else {
          this.threatIntelError = response.message || '查询失败'
        }
      }).catch(error => {
        this.threatIntelLoading = false
        this.threatIntelError = error.response?.data?.message || '网络请求失败'
        console.error('威胁情报查询失败:', error)
      })
    }
  }
}
</script>

<style scoped>
.filter-container {
  padding-bottom: 10px;
}
.filter-item {
  margin-right: 10px;
  margin-bottom: 10px;
}
.packet-data {
  margin-top: 20px;
  border: 1px solid #ebeef5;
  padding: 15px;
  background-color: #f8f8f8;
  border-radius: 4px;
}
.packet-data h3 {
  margin-top: 0;
  margin-bottom: 10px;
  font-size: 16px;
  font-weight: bold;
}
.packet-data pre {
  margin: 0;
}

.threat-intel-container {
  padding: 20px 0;
}

.query-section {
  margin-bottom: 20px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.result-section {
  margin-top: 20px;
}

.intel-source {
  margin-bottom: 30px;
}

.intel-source h4 {
  color: #409eff;
  margin-bottom: 15px;
  padding-bottom: 8px;
  border-bottom: 2px solid #409eff;
}

.intel-source h5 {
  color: #606266;
  margin: 20px 0 10px 0;
}

.malware-info {
  margin-top: 20px;
}

.threat-tags {
  margin-top: 20px;
}

.tags-container {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.error-section {
  margin-top: 20px;
}

.packet-data pre {
  white-space: pre-wrap;
  word-wrap: break-word;
  font-family: monospace;
  font-size: 14px;
  line-height: 1.5;
}
</style>