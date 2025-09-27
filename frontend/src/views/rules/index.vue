<template>
  <router-view v-if="$route.path !== '/rules'"></router-view>
  <div v-else class="rules-container">
    <!-- 页面标题区域 -->
    <div class="page-header">
      <div class="header-content">
        <h1 class="page-title">
          <el-icon class="title-icon"><Document /></el-icon>
          规则管理
        </h1>
        <p class="page-subtitle">管理Suricata检测规则</p>
      </div>
    </div>

    <!-- 导航组件 -->
    <div class="nav-section">
      <RuleNav active="rules" />
    </div>





    <!-- 统计卡片区域 -->
    <div class="stats-section">
      <div class="stats-card">
        <div class="section-title">
          <h2>规则概览</h2>
          <span class="section-subtitle">规则状态统计</span>
        </div>
        <el-row :gutter="24" class="stats-cards">
          <el-col :span="4">
            <div class="stat-card stat-card-primary">
              <div class="stat-card-content">
                <div class="stat-value">{{ totalRules || 0 }}</div>
                <div class="stat-title">规则总数</div>
              </div>
              <div class="stat-icon">
                <el-icon><Document /></el-icon>
              </div>
            </div>
          </el-col>
          <el-col :span="4">
            <div class="stat-card stat-card-success">
              <div class="stat-card-content">
                <div class="stat-value">{{ enabledCount || 0 }}</div>
                <div class="stat-title">启用规则</div>
              </div>
              <div class="stat-icon">
                <el-icon><SuccessFilled /></el-icon>
              </div>
            </div>
          </el-col>
          <el-col :span="4">
            <div class="stat-card stat-card-info">
              <div class="stat-card-content">
                <div class="stat-value">{{ disabledCount || 0 }}</div>
                <div class="stat-title">禁用规则</div>
              </div>
              <div class="stat-icon">
                <el-icon><CircleClose /></el-icon>
              </div>
            </div>
          </el-col>
          <el-col :span="4">
            <div class="stat-card stat-card-warning">
              <div class="stat-card-content">
                <div class="stat-value">{{ categories.length || 0 }}</div>
                <div class="stat-title">启用规则分类</div>
              </div>
              <div class="stat-icon">
                <el-icon><Folder /></el-icon>
              </div>
            </div>
          </el-col>
          <el-col :span="4">
            <div class="stat-card stat-card-info">
              <div class="stat-card-content">
                <div class="stat-value">{{ onlineNodesCount || 0 }}</div>
                <div class="stat-title">在线节点</div>
              </div>
              <div class="stat-icon">
                <el-icon><Connection /></el-icon>
              </div>
            </div>
          </el-col>
        </el-row>
      </div>
    </div>

    <!-- 规则列表区域 -->
    <div class="table-section">
      <div class="table-card">
        <!-- 操作和筛选区域 -->
        <div class="action-filter-section">
          <div class="filter-header">
            <div class="header-left">
              <h3 class="filter-title">
                <el-icon><List /></el-icon>
                规则列表
              </h3>
              <span class="table-subtitle">共 {{ total }} 条规则</span>
            </div>
            <div class="header-right">
              <el-button type="primary" @click="handleCreate">
                <el-icon><Plus /></el-icon>
                新建规则
              </el-button>
              <el-button type="success" @click="handleImport">
                <el-icon><Upload /></el-icon>
                导入规则
              </el-button>
              <el-button type="info" @click="handleExport">
                <el-icon><Download /></el-icon>
                导出规则
              </el-button>
              <el-button 
                type="warning" 
                @click="handleDeployAllEnabled" 
                :loading="deployAllLoading"
                :disabled="!enabledCount || !onlineNodesCount"
                :title="`当前有 ${enabledCount || 0} 条启用规则，${onlineNodesCount || 0} 个在线节点。点击后将下发所有启用规则到所有在线节点。`"
              >
                <el-icon><Upload /></el-icon>
                下发所有启用规则
                <span v-if="enabledCount > 0 && onlineNodesCount > 0" style="font-size: 12px; margin-left: 4px;">
                  (全量/{{ onlineNodesCount }})
                </span>
              </el-button>
              <el-button @click="getList" :loading="listLoading">
                <el-icon><RefreshRight /></el-icon>
                刷新
              </el-button>
            </div>
          </div>
          
          <!-- 筛选条件区域 -->
          <div class="filter-content">
            <el-row :gutter="16">
              <el-col :span="6">
                <el-select v-model="listQuery.categoryId" placeholder="规则分类" clearable>
                  <el-option v-for="item in categories" :key="item.id" :label="item.name" :value="item.id">
                    <span style="color: #409EFF">📁 {{ item.name }}</span>
                  </el-option>
                </el-select>
              </el-col>
              <el-col :span="6">
                <el-input 
                  v-model="listQuery.keyword" 
                  placeholder="规则内容" 
                  clearable
                  @keyup.enter="handleFilter"
                >
                  <template #prefix>
                    <el-icon><Search /></el-icon>
                  </template>
                </el-input>
              </el-col>
              <el-col :span="6">
                <el-select v-model="listQuery.status" placeholder="状态" clearable>
                  <el-option label="启用" :value="1">
                    <span style="color: #67C23A">● 启用</span>
                  </el-option>
                  <el-option label="禁用" :value="0">
                    <span style="color: #909399">● 禁用</span>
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
          </div>
        </div>

        <!-- 批量操作区域 -->
        <div v-if="selectedRows.length > 0" class="batch-actions" style="margin-bottom: 16px; padding: 12px; background: #f5f7fa; border-radius: 4px;">
          <span class="batch-info">已选择 {{ selectedRows.length }} 条规则</span>
          <div class="batch-buttons" style="float: right;">
            <el-button type="success" size="small" @click="handleBatchEnable">
              <el-icon><Check /></el-icon>
              批量启用
            </el-button>
            <el-button type="info" size="small" @click="handleBatchDisable">
              <el-icon><Close /></el-icon>
              批量禁用
            </el-button>
            <el-button type="warning" size="small" @click="handleDeploy">
              <el-icon><Upload /></el-icon>
              规则下发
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
            <el-table-column label="SID" prop="sid" width="100" align="center">
              <template #default="{ row }">
                <el-tag type="info" size="small">{{ row.sid }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="规则内容" prop="content" min-width="300" show-overflow-tooltip>
              <template #default="{ row }">
                <div class="rule-content">
                  <el-icon class="rule-icon"><Document /></el-icon>
                  <span>{{ row.content }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="分类" width="150" align="center">
              <template #default="{ row }">
                <el-tag type="primary" effect="light">
                  <el-icon style="margin-right: 4px"><Folder /></el-icon>
                  {{ getCategoryName(row.category?.id || row.category_id) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100" align="center">
              <template #default="{ row }">
                <el-tag :type="row.status === 1 ? 'success' : 'info'" effect="light">
                  <el-icon style="margin-right: 4px">
                    <Check v-if="row.status === 1" />
                    <Close v-else />
                  </el-icon>
                  {{ row.status === 1 ? '启用' : '禁用' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="创建时间" width="180" align="center">
              <template #default="{ row }">
                <span class="create-time">
                  <el-icon><Clock /></el-icon>
                  {{ formatDate(row.createTime) }}
                </span>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="280" align="center">
              <template #default="{ row }">
                <div class="action-buttons">
                  <el-button type="primary" link size="small" @click="handleUpdate(row)">
                    <el-icon><Edit /></el-icon>
                    编辑
                  </el-button>
                  <el-button v-if="row.status !== 1" type="success" link size="small" @click="handleEnable(row)">
                    <el-icon><Check /></el-icon>
                    启用
                  </el-button>
                  <el-button v-else type="warning" link size="small" @click="handleDisable(row)">
                    <el-icon><Close /></el-icon>
                    禁用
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

    <!-- 规则表单对话框 -->
    <el-dialog :title="textMap[dialogStatus]" v-model="dialogFormVisible" width="800px">
      <el-form ref="dataForm" :rules="rules" :model="temp" label-position="top">
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="规则分类" prop="categoryId">
              <el-select v-model="temp.categoryId" placeholder="请选择规则分类" style="width: 100%">
                <el-option v-for="item in categories" :key="item.id" :label="item.name" :value="item.id">
                  <span style="color: #409EFF">📁 {{ item.name }}</span>
                </el-option>
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="SID" prop="sid">
              <el-input v-model.number="temp.sid" type="number" placeholder="请输入规则SID">
                <template #prefix>
                  <el-icon><Key /></el-icon>
                </template>
              </el-input>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="规则描述" prop="msg">
          <el-input v-model="temp.msg" placeholder="请输入规则描述">
            <template #prefix>
              <el-icon><InfoFilled /></el-icon>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="规则内容" prop="content">
          <el-input v-model="temp.content" type="textarea" :rows="12" placeholder="请输入规则内容" />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="temp.status" :active-value="1" :inactive-value="0" active-text="启用" inactive-text="禁用" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="dialogFormVisible = false">取消</el-button>
          <el-button type="primary" @click="dialogStatus === 'create' ? createData() : updateData()">确认</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 导入规则对话框 -->
    <el-dialog title="导入规则" v-model="importDialogVisible" width="600px">
      <el-form ref="importForm" :model="importForm" label-position="top">
        <el-form-item label="规则分类（可选）" prop="categoryId">
          <el-select v-model="importForm.categoryId" placeholder="请选择规则分类（可选）" style="width: 100%">
            <el-option label="不指定分类" value="">
              <span style="color: #909399">📁 不指定分类</span>
            </el-option>
            <el-option v-for="item in categories" :key="item.id" :label="item.name" :value="item.id">
              <span style="color: #409EFF">📁 {{ item.name }}</span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="上传文件">
          <el-upload
            class="upload-demo"
            action="#"
            :auto-upload="false"
            :on-change="handleFileChange"
            :limit="1"
            :file-list="fileList"
            drag
          >
            <el-icon class="el-icon--upload"><upload-filled /></el-icon>
            <div class="el-upload__text">将文件拖到此处，或<em>点击上传</em></div>
            <template #tip>
              <div class="el-upload__tip">支持 .txt 和 .rules 格式的文件</div>
            </template>
          </el-upload>
        </el-form-item>
        <el-form-item label="规则内容" prop="content">
          <el-input v-model="importForm.content" type="textarea" :rows="15" placeholder="请输入规则内容或上传规则文件" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="importDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="importData">导入</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 规则下发对话框 -->
    <el-dialog title="规则下发" v-model="deployDialogVisible" width="500px">
      <el-form ref="deployForm" :model="deployForm" label-position="top">
        <el-form-item label="选择节点" prop="nodeIds">
          <div class="node-selection">
            <el-checkbox-group v-model="deployForm.nodeIds">
              <div v-for="node in nodes" :key="node.id" class="node-item">
                <el-checkbox :label="node.id">
                  <div class="node-info">
                    <span class="node-name">{{ node.name }}</span>
                    <span class="node-ip">{{ node.ip }}</span>
                  </div>
                </el-checkbox>
              </div>
            </el-checkbox-group>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="deployDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="deployRules" :loading="deployLoading">下发</el-button>
        </div>
      </template>
    </el-dialog>
    
    <!-- 规则下发结果对话框 -->
    <el-dialog title="规则下发结果" v-model="deployResultVisible" width="700px">
      <div v-if="deployResult">
        <el-alert
          :title="`规则下发完成，共 ${deployResult.total} 个节点，成功 ${deployResult.success} 个，失败 ${deployResult.failed} 个`"
          :type="deployResult.failed > 0 ? 'warning' : 'success'"
          :closable="false"
          show-icon
        />
        
        <div v-if="deployResult.successNodes && deployResult.successNodes.length > 0" style="margin-top: 20px">
          <h3>成功节点</h3>
          <el-table :data="deployResult.successNodes" border style="width: 100%">
            <el-table-column prop="name" label="节点名称" />
            <el-table-column prop="ip" label="IP地址" />
            <el-table-column prop="response" label="响应信息" show-overflow-tooltip />
          </el-table>
        </div>
        
        <div v-if="deployResult.failedNodes && deployResult.failedNodes.length > 0" style="margin-top: 20px">
          <h3>失败节点</h3>
          <el-table :data="deployResult.failedNodes" border style="width: 100%">
            <el-table-column prop="name" label="节点名称" />
            <el-table-column prop="ip" label="IP地址" />
            <el-table-column prop="error" label="错误信息" show-overflow-tooltip />
          </el-table>
        </div>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button type="primary" @click="deployResultVisible = false">确定</el-button>
        </div>
      </template>
    </el-dialog>
    
    <!-- 下发所有启用规则结果对话框 -->
    <el-dialog title="下发所有启用规则结果" v-model="deployAllResultVisible" width="800px">
      <div v-if="deployAllResult">
        <el-alert
          :title="deployAllResult.message"
          :type="deployAllResult.failed_nodes > 0 ? 'warning' : 'success'"
          :closable="false"
          show-icon
        />
        
        <div style="margin-top: 20px">
          <el-descriptions :column="3" border>
            <el-descriptions-item label="总节点数">{{ deployAllResult.total_nodes }}</el-descriptions-item>
            <el-descriptions-item label="成功节点数">{{ deployAllResult.success_nodes }}</el-descriptions-item>
            <el-descriptions-item label="失败节点数">{{ deployAllResult.failed_nodes }}</el-descriptions-item>
            <el-descriptions-item label="总规则数">{{ deployAllResult.total_rules }}</el-descriptions-item>
            <el-descriptions-item label="成功下发规则数">{{ deployAllResult.success_rules }}</el-descriptions-item>
            <el-descriptions-item label="失败规则数">{{ deployAllResult.failed_rules }}</el-descriptions-item>
          </el-descriptions>
        </div>
        
        <!-- 成功节点列表 -->
        <div v-if="deployAllResult.details && deployAllResult.details.success_nodes && deployAllResult.details.success_nodes.length > 0" style="margin-top: 20px">
          <h4 style="margin: 0 0 12px 0; color: #67C23A;">
            <el-icon><SuccessFilled /></el-icon>
            成功下发节点 ({{ deployAllResult.details.success_nodes.length }})
          </h4>
          <el-table :data="deployAllResult.details.success_nodes" border size="small" style="width: 100%">
            <el-table-column prop="name" label="节点名称" width="150" />
            <el-table-column prop="ip" label="IP地址" width="120" />
            <el-table-column prop="status" label="状态" width="80">
              <template #default="{ row }">
                <el-tag type="success" size="small">在线</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="下发状态" width="100">
              <template #default="{ row }">
                <el-tag type="success" size="small">成功</el-tag>
              </template>
            </el-table-column>
          </el-table>
        </div>
        
        <!-- 成功规则列表 -->
        <div v-if="deployAllResult.details && deployAllResult.details.success_rules && deployAllResult.details.success_rules.length > 0" style="margin-top: 20px">
          <h4 style="margin: 0 0 12px 0; color: #67C23A;">
            <el-icon><Document /></el-icon>
            成功下发规则 ({{ deployAllResult.details.success_rules.length }})
          </h4>
          <el-table :data="deployAllResult.details.success_rules.slice(0, 10)" border size="small" style="width: 100%">
            <el-table-column prop="sid" label="SID" width="100" />
            <el-table-column prop="content" label="规则内容" show-overflow-tooltip />
            <el-table-column prop="status" label="状态" width="80">
              <template #default="{ row }">
                <el-tag type="success" size="small">启用</el-tag>
              </template>
            </el-table-column>
          </el-table>
          <div v-if="deployAllResult.details.success_rules.length > 10" style="margin-top: 8px; text-align: center; color: #909399; font-size: 12px;">
            显示前10条规则，共 {{ deployAllResult.details.success_rules.length }} 条
          </div>
        </div>
        
        <div v-if="deployAllResult.failed_nodes > 0" style="margin-top: 20px">
          <el-alert
            title="部分节点下发失败"
            description="请检查失败节点的网络连接和配置"
            type="warning"
            :closable="false"
            show-icon
          />
        </div>
        
        <div v-if="deployAllResult.failed_rules > 0" style="margin-top: 20px">
          <el-alert
            title="部分规则下发失败"
            description="请检查失败规则的格式和内容"
            type="warning"
            :closable="false"
            show-icon
          />
        </div>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button type="primary" @click="deployAllResultVisible = false">确定</el-button>
          <el-button @click="refreshAfterDeploy">刷新数据</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { getRules, createRule, updateRule, deleteRule, enableRule, disableRule, batchEnableRules, batchDisableRules, importRules, exportRules, deployRules, deployAllEnabledRules, getRuleStatistics } from '@/api/rules'
import { getEnabledCategories } from '@/api/ruleCategories'
import { getNodes } from '@/api/nodes'
import Pagination from '@/components/Pagination/index.vue'
import { formatDate } from '@/utils'
import request from '@/utils/request'
import RuleNav from '@/components/RuleNav/index.vue'

export default {
  name: 'RuleList',
  components: { Pagination, RuleNav },
  data() {
    return {
      list: [],
      total: 0,
      listLoading: true,
      listQuery: {
        page: 1,
        size: 10,
        categoryId: undefined,
        keyword: '',
        status: null
      },
      selectedRows: [],
      categories: [],
      nodes: [],
      // 添加统计数据
      totalRules: 0, // 规则总数（不受筛选条件影响）
      enabledCount: 0,
      disabledCount: 0,
      onlineNodesCount: 0, // 在线节点数量
      temp: {
        id: undefined,
        sid: undefined,
        msg: '',
        content: '',
        categoryId: undefined,
        status: 1
      },
      importForm: {
        categoryId: undefined,
        content: ''
      },
      fileList: [],
      deployForm: {
        nodeIds: []
      },
      deployLoading: false,
      deployResultVisible: false,
      deployResult: null,
      deployAllLoading: false,
      deployAllResultVisible: false,
      deployAllResult: null,
      dialogFormVisible: false,
      importDialogVisible: false,
      deployDialogVisible: false,
      dialogStatus: '',
      textMap: {
        update: '编辑规则',
        create: '创建规则'
      },
      rules: {
        sid: [{ required: true, message: '请输入规则SID', trigger: 'blur' },
          { type: 'number', message: 'SID必须为数字', trigger: 'blur' }],
        categoryId: [{ required: true, message: '请选择规则分类', trigger: 'change' }],
        content: [{ required: true, message: '请输入规则内容', trigger: 'blur' }]
      }
    }
  },
  computed: {
    // 移除错误的computed属性，使用data中的统计数据
  },
  created() {
    this.getList()
    this.getEnabledCategories()
    this.getNodes()
    this.getStatistics()
  },
  methods: {
    formatDate,
    getList() {
      this.listLoading = true
      getRules(this.listQuery).then(response => {
        this.list = response.data.rules || []
        this.total = response.data.total || 0
        this.listLoading = false
      }).catch(error => {
        console.error('获取规则列表失败:', error)
        this.list = []
        this.total = 0
        this.listLoading = false
      })
    },
    // 获取统计数据
    getStatistics() {
      // 获取规则统计信息
      getRuleStatistics().then(response => {
        this.totalRules = response.data.total_rules || 0
        this.enabledCount = response.data.enabled_rules || 0
        this.disabledCount = response.data.disabled_rules || 0
      }).catch(error => {
        console.error('获取规则统计失败:', error)
        this.totalRules = 0
        this.enabledCount = 0
        this.disabledCount = 0
      })
    },
    getEnabledCategories() {
      getEnabledCategories().then(response => {
        this.categories = response.data.categories || response.data || []
      }).catch(error => {
        console.error('获取规则分类失败:', error)
        this.categories = []
      })
    },
    getNodes() {
      getNodes().then(response => {
        this.nodes = response.data.nodes || response.data || []
        // 计算在线节点数量
        this.onlineNodesCount = this.nodes.filter(node => node.status === 1).length
      }).catch(error => {
        console.error('获取节点列表失败:', error)
        this.nodes = []
        this.onlineNodesCount = 0
      })
    },
    getCategoryName(categoryId) {
      if (!categoryId) return '未分类'
      const category = this.categories.find(item => item.id === categoryId)
      return category ? category.name : '未分类'
    },
    handleFilter() {
      this.listQuery.page = 1
      this.getList()
    },
    resetFilter() {
      this.listQuery = {
        page: 1,
        size: 10,
        categoryId: undefined,
        keyword: '',
        status: null
      }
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
    resetTemp() {
      this.temp = {
        id: undefined,
        sid: undefined,
        msg: '',
        content: '',
        categoryId: undefined,
        status: 1
      }
    },
    handleCreate() {
      this.resetTemp()
      this.dialogStatus = 'create'
      this.dialogFormVisible = true
      this.$nextTick(() => {
        this.$refs['dataForm'].clearValidate()
      })
    },
    createData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          const tempData = Object.assign({}, this.temp)
          // 发送category_id而不是categoryId
          tempData.category_id = tempData.categoryId
          // 删除前端使用的categoryId字段
          delete tempData.categoryId
          createRule(tempData).then(() => {
            this.dialogFormVisible = false
            this.$notify({
              title: '成功',
              message: '创建成功',
              type: 'success',
              duration: 2000
            })
            this.getList()
            // 更新统计数据
            this.getStatistics()
          })
        }
      })
    },
    handleUpdate(row) {
      // this.temp = Object.assign({}, row)
      this.temp = {
        id: row.id,
        sid: row.sid,
        msg: row.msg,
        content: row.content,
        categoryId: row.category_id || (row.category && row.category.id),
        status: row.status
      }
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
          // 发送category_id而不是category对象
          tempData.category_id = tempData.categoryId
          // 删除前端使用的categoryId字段
          delete tempData.categoryId
          updateRule(tempData.id, tempData).then(() => {
            this.dialogFormVisible = false
            this.$notify({
              title: '成功',
              message: '更新成功',
              type: 'success',
              duration: 2000
            })
            this.getList()
            // 更新统计数据
            this.getStatistics()
          })
        }
      })
    },
    handleDelete(row) {
      this.$confirm('确认删除该规则吗?', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        deleteRule(row.id).then(() => {
          this.$notify({
            title: '成功',
            message: '删除成功',
            type: 'success',
            duration: 2000
          })
          this.getList()
          // 更新统计数据
          this.getStatistics()
        })
      })
    },
    handleEnable(row) {
      enableRule(row.id).then(() => {
        this.$notify({
          title: '成功',
          message: '规则已启用',
          type: 'success',
          duration: 2000
        })
        row.status = 1
        // 更新统计数据
        this.getStatistics()
      })
    },
    handleDisable(row) {
      disableRule(row.id).then(() => {
        this.$notify({
          title: '成功',
          message: '规则已禁用',
          type: 'success',
          duration: 2000
        })
        row.status = 0
        // 更新统计数据
        this.getStatistics()
      })
    },
    handleBatchEnable() {
      if (this.selectedRows.length === 0) {
        this.$message({
          message: '请选择要启用的规则',
          type: 'warning'
        })
        return
      }
      const ids = this.selectedRows.map(item => item.id)
      batchEnableRules(ids).then(response => {
        this.$notify({
          title: '成功',
          message: `成功启用 ${response.data} 条规则`,
          type: 'success',
          duration: 2000
        })
        this.getList()
        // 更新统计数据
        this.getStatistics()
      })
    },
    handleBatchDisable() {
      if (this.selectedRows.length === 0) {
        this.$message({
          message: '请选择要禁用的规则',
          type: 'warning'
        })
        return
      }
      const ids = this.selectedRows.map(item => item.id)
      batchDisableRules(ids).then(response => {
        this.$notify({
          title: '成功',
          message: `成功禁用 ${response.data} 条规则`,
          type: 'success',
          duration: 2000
        })
        this.getList()
        // 更新统计数据
        this.getStatistics()
      })
    },
    handleFileChange(file) {
      // 当选择文件后，读取文件内容并填充到文本框
      const reader = new FileReader()
      reader.onload = (e) => {
        this.importForm.content = e.target.result
      }
      reader.readAsText(file.raw)
    },
    handleImport() {
      this.importForm = {
        categoryId: undefined,
        content: ''
      }
      this.fileList = []
      this.importDialogVisible = true
    },
    importData() {
      if (!this.importForm.content) {
        this.$message({
          message: '请输入规则内容或上传规则文件',
          type: 'warning'
        })
        return
      }
      
      // 立即关闭对话框
      this.importDialogVisible = false
      
      // 显示加载提示
      const loading = this.$loading({
        lock: true,
        text: '正在导入规则，请稍候...',
        spinner: 'el-icon-loading',
        background: 'rgba(0, 0, 0, 0.7)'
      })
      
      // 如果有上传文件，则使用文件上传接口
      if (this.fileList.length > 0) {
        const formData = new FormData()
        formData.append('file', this.fileList[0].raw)
        // 只有当选择了分类时才添加categoryId参数
        if (this.importForm.categoryId) {
          formData.append('categoryId', this.importForm.categoryId)
        }
        
        request({
          url: this.importForm.categoryId ? `/v1/rules/import-file?categoryId=${this.importForm.categoryId}` : '/v1/rules/import-file',
          method: 'post',
          data: formData,
          headers: {
            'Content-Type': 'multipart/form-data'
          },
          timeout: 300000 // 5分钟超时
        }).then(response => {
          loading.close()
          this.$notify({
            title: '成功',
            message: `成功导入 ${response.data.imported_count} 条规则`,
            type: 'success',
            duration: 3000
          })
          this.getList()
          // 更新统计数据
          this.getStatistics()
        }).catch(error => {
          loading.close()
          this.$message({
            message: '导入规则失败: ' + (error.message || '未知错误'),
            type: 'error',
            duration: 5000
          })
        })
      } else {
        // 否则使用新的文本导入接口
        const importData = {
          content: this.importForm.content
        }
        // 只有当选择了分类时才添加categoryId
        if (this.importForm.categoryId) {
          importData.categoryId = this.importForm.categoryId
        }
        
        request({
          url: '/v1/rules/import-text',
          method: 'post',
          data: importData,
          timeout: 300000 // 5分钟超时
        }).then(response => {
          loading.close()
          this.$notify({
            title: '成功',
            message: `成功导入 ${response.data.imported_count} 条规则`,
            type: 'success',
            duration: 3000
          })
          this.getList()
          // 更新统计数据
          this.getStatistics()
        }).catch(error => {
          loading.close()
          this.$message({
            message: '导入规则失败: ' + (error.message || '未知错误'),
            type: 'error',
            duration: 5000
          })
        })
      }
    },
    handleExport() {
      exportRules(this.listQuery.categoryId,true).then(response => {
        const content = response.data
        const blob = new Blob([content], { type: 'text/plain' })
        const link = document.createElement('a')
        link.href = URL.createObjectURL(blob)
        link.download = '规则导出.txt'
        link.click()
        URL.revokeObjectURL(link.href)
      })
    },
    handleDeploy() {
      this.deployForm = {
        nodeIds: []
      }
      this.deployDialogVisible = true
    },
    deployRules() {
      if (this.deployForm.nodeIds.length === 0) {
        this.$message({
          message: '请选择要下发的节点',
          type: 'warning'
        })
        return
      }
      
      this.deployLoading = true
      // 调用下发规则API
      deployRules(this.deployForm.nodeIds).then(response => {
        this.deployDialogVisible = false
        this.deployResultVisible = true
        this.deployResult = response.data
      }).catch(error => {
        this.$message({
          message: '规则下发失败：' + (error.message || '未知错误'),
          type: 'error'
        })
      }).finally(() => {
        this.deployLoading = false
      })
    },
    // 导航到每日新增规则页面
    goToDailyRules() {
      this.$router.push('/rules/daily')
    },
    // 导航到规则管理页面
    goToRuleManagement() {
      // 当前已在规则管理页面，无需跳转
    },
    // 导航到规则分类页面
    goToRuleCategories() {
      this.$router.push('/rules/categories')
    },
    // 下发所有启用规则到所有在线节点
    handleDeployAllEnabled() {
      // 获取所有在线节点
      const onlineNodes = this.nodes.filter(node => node.status === 1)
      
      if (onlineNodes.length === 0) {
        this.$message({
          message: '当前没有在线节点，无法下发规则',
          type: 'warning'
        })
        return
      }
      
      // 获取所有启用的规则
      const enabledRules = this.list.filter(rule => rule.status === 1)
      
      if (enabledRules.length === 0) {
        this.$message({
          message: '当前没有启用的规则，无法下发',
          type: 'warning'
        })
        return
      }
      
      // 显示确认对话框
      this.$confirm(
        `确认将所有启用的规则下发给 ${onlineNodes.length} 个在线节点吗？\n\n` +
        `在线节点：${onlineNodes.map(n => `${n.name} (${n.ip})`).join(', ')}\n\n` +
        `下发内容：所有启用的规则（当前共 ${this.enabledCount} 条）\n\n` +
        `注意：此操作将覆盖目标节点上的现有规则配置，请确认节点已做好备份。`,
        '下发所有启用规则',
        {
          confirmButtonText: '确认下发',
          cancelButtonText: '取消',
          type: 'warning',
          dangerouslyUseHTMLString: true
        }
      ).then(() => {
        this.deployAllLoading = true
        
        // 构建API请求参数 - 根据后端结构体定义
        const requestData = {
          node_ids: onlineNodes.map(n => n.id),  // 后端期望的字段名是 node_ids
          rule_ids: [],                           // 空数组表示下发所有规则
          force_sync: true                        // 强制同步，确保规则完全覆盖
        }
        
        console.log('下发所有启用规则 - 请求数据:', requestData)
        
        // 调用API下发所有启用规则到所有在线节点（全量规则下发）
        this.deployAllEnabledRules(requestData)
      }).catch(() => {
        // 用户取消
      })
    },
    
    // 执行下发所有启用规则（全量规则下发）
    deployAllEnabledRules(requestData) {
      // 显示进度信息 - 全量规则下发
      this.$message.info(`正在下发所有启用规则到 ${requestData.node_ids.length} 个节点，请稍候...`)
      
      // 显示加载状态
      const loadingMessage = this.$message({
        message: '正在下发所有启用规则，请稍候...',
        type: 'info',
        duration: 0,
        showClose: false
      })
      
      console.log('下发所有启用规则 - 请求数据:', requestData)
      console.log('节点ID列表:', requestData.node_ids)
      
      // 调用真实的API接口 - 全量规则下发
      deployAllEnabledRules(requestData).then(response => {
        // 关闭加载消息
        loadingMessage.close()
        this.deployAllLoading = false
        
        // 处理API返回的真实数据
        const result = response.data || response
        
        // 构建结果对象 - 全量规则下发
        const deployResult = {
          total_nodes: result.total_nodes || requestData.node_ids.length,
          success_nodes: result.success_nodes || 0,
          failed_nodes: result.failed_nodes || 0,
          total_rules: result.total_rules || this.enabledCount || 0,  // 使用统计的启用规则数量
          success_rules: result.success_rules || this.enabledCount || 0,
          failed_rules: result.failed_rules || 0,
          message: result.message || `下发完成，成功下发所有启用规则到 ${result.success_nodes || 0} 个节点`,
          details: {
            success_nodes: result.success_nodes_details || this.nodes.filter(n => requestData.node_ids.includes(n.id) && n.status === 1),
            failed_nodes: result.failed_nodes_details || [],
            success_rules: result.success_rules_details || this.list.filter(r => r.status === 1),  // 所有启用的规则
            failed_rules: result.failed_rules_details || []
          }
        }
        
        this.deployAllResult = deployResult
        this.deployAllResultVisible = true
        
        // 根据结果显示不同的消息
        if (deployResult.failed_nodes > 0 || deployResult.failed_rules > 0) {
          this.$message.warning(deployResult.message)
        } else {
          this.$message.success(deployResult.message)
        }
        
        // 刷新统计数据
        this.getStatistics()
        this.getNodes()
        
      }).catch(error => {
        // 关闭加载消息
        loadingMessage.close()
        this.deployAllLoading = false
        
        // 处理错误情况
        console.error('下发所有启用规则失败:', error)
        
        const errorMessage = error.message || '下发失败，请检查网络连接或联系管理员'
        this.$message.error(errorMessage)
        
        // 显示错误结果 - 全量规则下发
        const errorResult = {
          total_nodes: requestData.node_ids.length,
          success_nodes: 0,
          failed_nodes: requestData.node_ids.length,
          total_rules: this.enabledCount || 0,  // 使用统计的启用规则数量
          success_rules: 0,
          failed_rules: this.enabledCount || 0,
          message: `下发失败：${errorMessage}`,
          details: {
            success_nodes: [],
            failed_nodes: this.nodes.filter(n => requestData.node_ids.includes(n.id)),
            success_rules: [],
            failed_rules: this.list.filter(r => r.status === 1)  // 所有启用的规则
          }
        }
        
        this.deployAllResult = errorResult
        this.deployAllResultVisible = true
      })
    },
    
    // 下发后刷新数据
    refreshAfterDeploy() {
      this.deployAllResultVisible = false
      this.getList()
      this.getStatistics()
      this.getNodes()
      this.$message.success('数据已刷新')
    }
  }
}
</script>

<style scoped>
.rules-container {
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

/* 导航区域 */
.nav-section {
  margin-bottom: 32px;
}

/* 统计卡片区域 */
.stats-section {
  margin-bottom: 32px;
}

.stats-card {
  background: white;
  border-radius: 16px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.08);
  padding: 32px;
  overflow: hidden;
}

.section-title {
  display: flex;
  align-items: baseline;
  gap: 12px;
  margin-bottom: 24px;
}

.section-title h2 {
  margin: 0;
  font-size: 22px;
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
  padding: 28px;
  background: linear-gradient(135deg, #f8fafc 0%, #f1f5f9 100%);
  border-radius: 12px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.06);
  transition: all 0.3s ease;
  overflow: hidden;
  cursor: pointer;
  border: 1px solid #e2e8f0;
}

.stat-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 30px rgba(0, 0, 0, 0.12);
  border-color: #cbd5e1;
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


.stat-card-info::before {
  background: linear-gradient(90deg, #95a5a6, #7f8c8d);
}

.stat-card-warning::before {
  background: linear-gradient(90deg, #f39c12, #e67e22);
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
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 24px;
  background: #fafafa;
  border-bottom: 1px solid #f0f0f0;
}

.header-right {
  display: flex;
  gap: 8px;
  align-items: center;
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

.batch-buttons {
  display: flex;
  gap: 8px;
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
.rule-content {
  display: flex;
  align-items: center;
  gap: 8px;
}

.rule-icon {
  color: #409EFF;
  flex-shrink: 0;
}

.create-time {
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

/* 节点选择样式 */
.node-selection {
  max-height: 300px;
  overflow-y: auto;
}

.node-item {
  margin-bottom: 12px;
  padding: 8px;
  border: 1px solid #e0e0e0;
  border-radius: 6px;
  transition: all 0.3s;
}

.node-item:hover {
  background: #f5f5f5;
}

.node-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.node-name {
  font-weight: 600;
  color: #2c3e50;
}

.node-ip {
  font-size: 12px;
  color: #7f8c8d;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .rules-container {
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
  
  .header-actions {
    flex-direction: column;
    gap: 8px;
  }
  
  .batch-actions {
    flex-direction: column;
    gap: 12px;
    align-items: flex-start;
  }
  
  .batch-buttons {
    width: 100%;
    justify-content: flex-start;
  }
}
</style>