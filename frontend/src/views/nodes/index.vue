<template>
  <div class="nodes-container">
    <!-- 页面标题区域 -->
    <div class="page-header">
      <div class="header-content">
        <h1 class="page-title">
          <el-icon class="title-icon"><Monitor /></el-icon>
          节点管理
        </h1>
        <p class="page-subtitle">管理和监控Suricata节点状态</p>
      </div>
      <div class="header-actions">
        <div class="auto-refresh-status">
          <el-icon class="refresh-icon" :class="{ rotating: listLoading }"><RefreshRight /></el-icon>
          <span class="status-text">{{ lastUpdateTime ? `最后更新: ${formatTime(lastUpdateTime)}` : '正在加载...' }}</span>
          <el-divider direction="vertical" />
        </div>
        <el-button type="primary" @click="handleCreate">
          <el-icon><Plus /></el-icon>
          新增节点
        </el-button>
        <el-button type="warning" @click="checkHealth" :loading="healthChecking">
          <el-icon><RefreshRight /></el-icon>
          检查健康状态
        </el-button>
      </div>
    </div>

    <!-- 统计卡片区域 -->
    <div class="stats-section">
      <div class="section-title">
        <h2>节点概览</h2>
        <span class="section-subtitle">节点状态实时监控</span>
      </div>
      <el-row :gutter="24" class="stats-cards">
        <el-col :span="6">
          <div class="stat-card stat-card-primary">
            <div class="stat-card-content">
              <div class="stat-value">{{ statistics.total || 0 }}</div>
              <div class="stat-title">节点总数</div>
            </div>
            <div class="stat-icon">
              <el-icon><Monitor /></el-icon>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card stat-card-success">
            <div class="stat-card-content">
              <div class="stat-value">{{ statistics.online || 0 }}</div>
              <div class="stat-title">在线节点</div>
            </div>
            <div class="stat-icon">
              <el-icon><SuccessFilled /></el-icon>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card stat-card-info">
            <div class="stat-card-content">
              <div class="stat-value">{{ statistics.offline || 0 }}</div>
              <div class="stat-title">离线节点</div>
            </div>
            <div class="stat-icon">
              <el-icon><CircleClose /></el-icon>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="stat-card stat-card-danger">
            <div class="stat-card-content">
              <div class="stat-value">{{ statistics.error || 0 }}</div>
              <div class="stat-title">异常节点</div>
            </div>
            <div class="stat-icon">
              <el-icon><Warning /></el-icon>
            </div>
          </div>
        </el-col>
      </el-row>
    </div>

    <!-- 搜索和操作区域 -->
    <div class="filter-section">
      <div class="filter-card">
        <div class="filter-header">
          <h3 class="filter-title">
            <el-icon><Search /></el-icon>
            筛选条件
          </h3>
        </div>
        <div class="filter-content">
          <el-row :gutter="16">
            <el-col :span="6">
              <el-input 
                v-model="listQuery.name" 
                placeholder="节点名称" 
                clearable
                @keyup.enter="handleFilter"
              >
                <template #prefix>
                  <el-icon><User /></el-icon>
                </template>
              </el-input>
            </el-col>
            <el-col :span="6">
              <el-input 
                v-model="listQuery.ip" 
                placeholder="IP地址" 
                clearable
                @keyup.enter="handleFilter"
              >
                <template #prefix>
                  <el-icon><Location /></el-icon>
                </template>
              </el-input>
            </el-col>
            <el-col :span="6">
              <el-select v-model="listQuery.status" placeholder="节点状态" clearable>
                <el-option label="在线" :value="1">
                  <span style="color: #67C23A">● 在线</span>
                </el-option>
                <el-option label="离线" :value="0">
                  <span style="color: #909399">● 离线</span>
                </el-option>
                <el-option label="异常" :value="2">
                  <span style="color: #F56C6C">● 异常</span>
                </el-option>
              </el-select>
            </el-col>
            <el-col :span="6">
              <el-button type="primary" @click="handleFilter">
                <el-icon><Search /></el-icon>
                搜索
              </el-button>
              <el-button @click="resetFilter">
                <el-icon><RefreshLeft /></el-icon>
                重置
              </el-button>
            </el-col>
          </el-row>
          <el-row v-if="selectedNodes.length > 0" style="margin-top: 16px">
            <el-col :span="24">
              <div class="batch-actions">
                <span class="batch-info">已选择 {{ selectedNodes.length }} 个节点</span>
                <el-button 
                  type="success" 
                  size="small"
                  @click="handleReloadRules"
                >
                  <el-icon><RefreshRight /></el-icon>
                  批量重载规则
                </el-button>
              </div>
            </el-col>
          </el-row>
        </div>
      </div>
    </div>

    <!-- 节点列表区域 -->
    <div class="table-section">
      <div class="table-card">
        <div class="table-header">
          <div class="header-left">
            <h3 class="table-title">
              <el-icon><List /></el-icon>
              节点列表
            </h3>
            <span class="table-subtitle">共 {{ total }} 个节点</span>
          </div>
          <div class="header-right">
            <el-button type="primary" @click="getList" :loading="listLoading">
              <el-icon><RefreshRight /></el-icon>
              刷新
            </el-button>
          </div>
        </div>
        <div class="table-content">
          <el-table
            v-loading="listLoading"
            :data="list"
            element-loading-text="加载中..."
            @selection-change="handleSelectionChange"
            :header-cell-style="{background:'#fafafa', color: '#333'}"
            stripe
          >
            <el-table-column type="selection" width="55" />
            <!-- <el-table-column label="ID" prop="id" width="80" align="center" /> -->
            <el-table-column label="节点名称" prop="name" min-width="120">
              <template #default="{ row }">
                <div class="node-name">
                  <el-icon class="node-icon"><Monitor /></el-icon>
                  <span>{{ row.name }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="IP地址" prop="ip" width="150" align="center" />
            <el-table-column label="端口" prop="port" width="100" align="center" />
            <el-table-column label="状态" width="100" align="center">
              <template #default="{ row }">
                <el-tag :type="getStatusType(row.status)" effect="light">
                  {{ getStatusText(row.status) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="最后在线时间" width="180" align="center">
              <template #default="{ row }">
                <span class="last-seen">
                  <el-icon><Clock /></el-icon>
                  {{ row.lastSeen ? formatDate(row.lastSeen) : '从未在线' }}
                </span>
              </template>
            </el-table-column>
            <el-table-column label="描述" prop="description" min-width="200" show-overflow-tooltip />
            <el-table-column label="操作" width="280" align="center">
              <template #default="{ row }">
                <div class="action-buttons">
                  <el-button type="primary" link size="small" @click="handleDetail(row)">
                    <el-icon><View /></el-icon>
                    详情
                  </el-button>
                  <el-button type="success" link size="small" @click="handleUpdate(row)">
                    <el-icon><Edit /></el-icon>
                    编辑
                  </el-button>
                  <el-button type="warning" link size="small" @click="handleRestart(row)">
                    <el-icon><RefreshRight /></el-icon>
                    重启
                  </el-button>
                  <el-button type="danger" link size="small" @click="handleDelete(row)">
                    <el-icon><Delete /></el-icon>
                    删除
                  </el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </div>
        <div class="table-footer">
          <pagination
            v-show="total > 0"
            :total="total"
            :page="listQuery.page"
            :limit="listQuery.size"
            @pagination="handlePagination"
          />
        </div>
      </div>
    </div>

    <!-- 节点表单对话框 -->
    <el-dialog v-model="dialogFormVisible" :title="textMap[dialogStatus]" width="600px">
      <el-form ref="dataForm" :rules="rules" :model="temp" label-position="top">
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="节点名称" prop="name">
              <el-input v-model="temp.name" placeholder="请输入节点名称">
                <template #prefix>
                  <el-icon><User /></el-icon>
                </template>
              </el-input>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="端口" prop="port">
              <el-input v-model.number="temp.port" type="number" placeholder="请输入端口">
                <template #prefix>
                  <el-icon><Connection /></el-icon>
                </template>
              </el-input>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="IP地址" prop="ip">
          <el-input v-model="temp.ip" placeholder="请输入IP地址">
            <template #prefix>
              <el-icon><Location /></el-icon>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="描述信息" prop="description">
          <el-input v-model="temp.description" type="textarea" :rows="3" placeholder="请输入节点描述信息" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="dialogFormVisible = false">取消</el-button>
          <el-button type="primary" @click="dialogStatus === 'create' ? createData() : updateData()">
            确认
          </el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { getNodes, getNodeDetail, createNode, updateNode, deleteNode, updateNodeStatus, getNodeStatistics, checkNodesHealth, restartNodeService } from '@/api/nodes'
import { reloadRules } from '@/api/rules'
import Pagination from '@/components/Pagination/index.vue'
import { formatDate } from '@/utils'

export default {
  name: 'NodeList',
  components: { Pagination },
  data() {
    return {
      list: null,
      total: 0,
      listLoading: true,
      healthChecking: false,
      autoRefreshTimer: null, // 自动刷新定时器
      refreshInterval: 30000, // 30秒刷新一次
      lastUpdateTime: null, // 最后更新时间
      listQuery: {
        page: 0,
        size: 10,
        name: '',
        ip: '',
        status: ''
      },
      statistics: {
        total: 0,
        online: 0,
        offline: 0,
        error: 0
      },
      temp: {
        id: undefined,
        name: '',
        ip: '',
        port: 8080,
        description: '',
        status: 0
      },
      dialogFormVisible: false,
      dialogStatus: '',
      textMap: {
        update: '编辑节点',
        create: '新增节点'
      },
      rules: {
        name: [{ required: true, message: '请输入节点名称', trigger: 'blur' }],
        ip: [{ required: true, message: '请输入IP地址', trigger: 'blur' },
          { pattern: /^((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/, message: 'IP地址格式不正确', trigger: 'blur' }],
        port: [{ required: true, message: '请输入端口', trigger: 'blur' }],
        description: [{ required: true, message: '请输入描述信息', trigger: 'blur' }]
      },
      selectedNodes: [],
    }
  },
  created() {
    this.getList()
    this.getStatistics()
    this.startAutoRefresh()
  },
  beforeDestroy() {
    this.stopAutoRefresh()
  },
  methods: {
    formatDate,
    // 格式化时间为简短格式
    formatTime(date) {
      if (!date) return ''
      const now = new Date()
      const diff = now.getTime() - date.getTime()
      
      if (diff < 60000) { // 小于1分钟
        return '刚刚'
      } else if (diff < 3600000) { // 小于1小时
        return `${Math.floor(diff / 60000)}分钟前`
      } else {
        return date.toLocaleTimeString('zh-CN', { hour12: false }).slice(0, 5)
      }
    },
    getList() {
      this.listLoading = true
      getNodes(this.listQuery).then(response => {
        this.list = response.data.nodes || []
        this.total = response.data.total || 0
        this.lastUpdateTime = new Date()
        this.listLoading = false
      }).catch(error => {
        console.error('获取节点列表失败:', error)
        this.listLoading = false
      })
    },
    getStatistics() {
      getNodeStatistics().then(response => {
        this.statistics = response.data
      })
    },
    getStatusText(status) {
      const statusMap = {
        0: '离线',
        1: '在线',
        2: '异常'
      }
      return statusMap[status] || '未知'
    },
    getStatusType(status) {
      const statusTypeMap = {
        0: 'info',
        1: 'success',
        2: 'danger'
      }
      return statusTypeMap[status] || ''
    },
    handleFilter() {
      this.listQuery.page = 1
      this.getList()
    },
    resetFilter() {
      this.listQuery = {
        page: 0,
        size: 10,
        name: '',
        ip: '',
        status: ''
      }
      this.getList()
    },
    handlePagination(pagination) {
      this.listQuery.page = pagination.page
      this.listQuery.size = pagination.limit
      this.getList()
    },
    resetTemp() {
      this.temp = {
        id: undefined,
        name: '',
        ip: '',
        port: 8080,
        description: '',
        status: 0
      }
    },
    handleDetail(row) {
      this.$router.push(`/nodes/${row.id}`)
    },
    handleCreate() {
      this.resetTemp()
      this.dialogStatus = 'create'
      this.dialogFormVisible = true
      this.$nextTick(() => {
        setTimeout(() => {
          if (this.$refs.dataForm) {
            this.$refs.dataForm.clearValidate();
          } else {
            console.error("表单引用未找到！");
          }
        }, 100);
      });
    },
    createData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          createNode(this.temp).then(() => {
            this.dialogFormVisible = false
            this.$notify({
              title: '成功',
              message: '创建成功',
              type: 'success',
              duration: 2000
            })
            this.getList()
            this.getStatistics()
          })
        }
      })
    },
    handleUpdate(row) {
      this.temp = Object.assign({}, row)
      this.dialogStatus = 'update'
      this.dialogFormVisible = true
      this.$nextTick(() => {
        this.$refs['dataForm'].clearValidate()
      })
    },
    updateData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          const tempData = Object.assign({}, this.temp)
          updateNode(tempData.id, tempData).then(() => {
            this.dialogFormVisible = false
            this.$notify({
              title: '成功',
              message: '更新成功',
              type: 'success',
              duration: 2000
            })
            this.getList()
          })
        }
      })
    },
    handleDelete(row) {
      this.$confirm('确认删除该节点吗?', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        deleteNode(row.id).then(() => {
          this.$notify({
            title: '成功',
            message: '删除成功',
            type: 'success',
            duration: 2000
          })
          this.getList()
          this.getStatistics()
        })
      })
    },
    handleRestart(row) {
      this.$confirm('确认重启该节点的服务吗?', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        restartNodeService(row.id).then(() => {
          this.$notify({
            title: '成功',
            message: '重启服务指令已发送',
            type: 'success',
            duration: 2000
          })
        })
      })
    },
    // 启动自动刷新
    startAutoRefresh() {
      this.autoRefreshTimer = setInterval(() => {
        this.getList()
        this.getStatistics()
      }, this.refreshInterval)
    },
    // 停止自动刷新
    stopAutoRefresh() {
      if (this.autoRefreshTimer) {
        clearInterval(this.autoRefreshTimer)
        this.autoRefreshTimer = null
      }
    },
    // 重启自动刷新
    restartAutoRefresh() {
      this.stopAutoRefresh()
      this.startAutoRefresh()
    },
    checkHealth() {
      this.healthChecking = true
      checkNodesHealth().then(response => {
        this.$notify({
          title: '成功',
          message: `已检查节点健康状态，${response.data || 0}个节点状态已更新`,
          type: 'success',
          duration: 2000
        })
        this.getList()
        this.getStatistics()
        // 重启自动刷新确保数据同步
        this.restartAutoRefresh()
      }).catch(() => {
        this.$notify({
          title: '错误',
          message: '节点健康检查失败',
          type: 'error',
          duration: 2000
        })
      }).finally(() => {
        this.healthChecking = false
      })
    },
    handleSelectionChange(val) {
      this.selectedNodes = val
    },
    handleReloadRules() {
      if (this.selectedNodes.length === 0) {
        this.$message.warning('请选择要重载规则的节点')
        return
      }

      const nodeIds = this.selectedNodes.map(node => node.id)
      this.$confirm(`确认重载选中的 ${this.selectedNodes.length} 个节点的规则吗?`, '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        reloadRules(nodeIds).then(response => {
          this.$notify({
            title: '成功',
            message: '规则重载指令已发送',
            type: 'success',
            duration: 2000
          })
        })
      })
    }
  }
}
</script>

<style scoped>
/* 自动刷新状态样式 */
.auto-refresh-status {
  display: flex;
  align-items: center;
  gap: 8px;
  color: rgba(255, 255, 255, 0.9);
  font-size: 14px;
}

.refresh-icon {
  font-size: 16px;
  transition: transform 0.3s ease;
}

.refresh-icon.rotating {
  animation: rotate 1s linear infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.status-text {
  font-size: 12px;
  opacity: 0.8;
}

.nodes-container {
  padding: 24px;
  min-height: 100vh;
}

/* 页面头部 */
.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 32px;
  padding: 24px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 12px;
  color: white;
  box-shadow: 0 8px 32px rgba(102, 126, 234, 0.3);
}

.header-content {
  flex: 1;
}

.page-title {
  display: flex;
  align-items: center;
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
  opacity: 0.9;
  font-weight: 400;
}

.header-actions {
  display: flex;
  gap: 12px;
}

/* 统计卡片区域 */
.stats-section {
  margin-bottom: 32px;
}

.section-title {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin-bottom: 20px;
}

.section-title h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  color: #2c3e50;
}

.section-subtitle {
  font-size: 14px;
  color: #7f8c8d;
}

.stats-cards {
  margin-bottom: 0;
}

.stat-card {
  position: relative;
  padding: 24px;
  background: white;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
  overflow: hidden;
  cursor: pointer;
}

.stat-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 30px rgba(0, 0, 0, 0.12);
}

.stat-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: linear-gradient(90deg, #3498db, #2ecc71);
}

.stat-card-danger::before {
  background: linear-gradient(90deg, #e74c3c, #c0392b);
}

.stat-card-success::before {
  background: linear-gradient(90deg, #2ecc71, #27ae60);
}

.stat-card-primary::before {
  background: linear-gradient(90deg, #3498db, #2980b9);
}

.stat-card-info::before {
  background: linear-gradient(90deg, #95a5a6, #7f8c8d);
}

.stat-card-content {
  position: relative;
  z-index: 2;
}

.stat-value {
  font-size: 32px;
  font-weight: 700;
  color: #2c3e50;
  margin-bottom: 8px;
  line-height: 1;
}

.stat-title {
  font-size: 14px;
  color: #7f8c8d;
  margin-bottom: 12px;
  font-weight: 500;
}

.stat-icon {
  position: absolute;
  top: 20px;
  right: 20px;
  font-size: 40px;
  opacity: 0.1;
  z-index: 1;
}

/* 筛选区域 */
.filter-section {
  margin-bottom: 32px;
}

.filter-card {
  background: white;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  overflow: hidden;
}

.filter-header {
  padding: 20px 24px;
  background: #fafafa;
  border-bottom: 1px solid #f0f0f0;
}

.filter-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #2c3e50;
}

.filter-content {
  padding: 24px;
}

.batch-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  background: #f0f9ff;
  border: 1px solid #bae6fd;
  border-radius: 8px;
}

.batch-info {
  color: #0369a1;
  font-weight: 500;
}

/* 表格区域 */
.table-section {
  margin-bottom: 32px;
}

.table-card {
  background: white;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  overflow: hidden;
}

.table-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 24px;
  background: #fafafa;
  border-bottom: 1px solid #f0f0f0;
}

.header-left {
  flex: 1;
}

.table-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 4px 0;
  font-size: 16px;
  font-weight: 600;
  color: #2c3e50;
}

.table-subtitle {
  font-size: 12px;
  color: #7f8c8d;
  margin: 0;
}

.table-content {
  padding: 0;
}

.table-footer {
  padding: 16px 24px;
  border-top: 1px solid #f0f0f0;
  background: #fafafa;
}

/* 表格内容样式 */
.node-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.node-icon {
  color: #3498db;
}

.last-seen {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #7f8c8d;
}

.action-buttons {
  display: flex;
  gap: 8px;
  justify-content: center;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .nodes-container {
    padding: 16px;
  }
  
  .page-header {
    flex-direction: column;
    gap: 16px;
    text-align: center;
  }
  
  .header-actions {
    justify-content: center;
  }
}

@media (max-width: 768px) {
  .stats-cards .el-col {
    margin-bottom: 16px;
  }
  
  .page-title {
    font-size: 24px;
  }
  
  .filter-content .el-col {
    margin-bottom: 16px;
  }
  
  .action-buttons {
    flex-direction: column;
    gap: 4px;
  }
}
</style>