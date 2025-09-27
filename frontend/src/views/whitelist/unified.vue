<template>
  <div class="app-container">
    <!-- 搜索和操作区域 -->
    <div class="filter-container">
      <el-select v-model="listQuery.type" placeholder="白名单类型" style="width: 150px" class="filter-item" clearable>
        <el-option label="全部" value="" />
        <el-option label="IP白名单" :value="1" />
        <el-option label="规则白名单" :value="2" />
        <el-option label="UID白名单" :value="4" />
        <el-option label="域名白名单" :value="5" />
        <el-option label="URL白名单" :value="6" />
      </el-select>
      <el-input v-model="listQuery.value" placeholder="白名单值" style="width: 200px" class="filter-item" @keyup.enter="handleFilter" />
      <el-input v-model="listQuery.description" placeholder="描述关键词" style="width: 200px" class="filter-item" @keyup.enter="handleFilter" />
      <el-button class="filter-item" type="primary" icon="el-icon-search" @click="handleFilter">搜索</el-button>
      <el-button class="filter-item" type="primary" icon="el-icon-plus" @click="handleCreate">新增白名单</el-button>
    </div>

    <!-- 表格区域 -->
    <el-table
      v-loading="listLoading"
      :data="list"
      element-loading-text="加载中..."
      border
      fit
      highlight-current-row
      style="width: 100%"
    >
      <el-table-column label="类型" align="center" width="120">
        <template #default="{row}">
          <el-tag :type="getTypeTagType(row.type)">{{ getTypeName(row.type) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="值" prop="value" align="center" min-width="200" :show-overflow-tooltip="true" />
      <el-table-column label="描述" prop="description" min-width="200" :show-overflow-tooltip="true" />
      <el-table-column label="创建时间" align="center" width="180">
        <template #default="{row}">
          <span>{{ formatDate(row.created_at) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="过期时间" align="center" width="180">
        <template #default="{row}">
          <span>{{ formatDate(row.expires_at) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="命中次数" align="center" width="120">
        <template #default="{row}">
          <span>{{ row.hit_count || 0 }}</span>
        </template>
      </el-table-column>
      <el-table-column label="状态" align="center" width="100">
        <template #default="{row}">
          <el-tag :type="row.status === 1 ? 'success' : 'danger'">
            {{ row.status === 1 ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" align="center" width="280" class-name="small-padding fixed-width">
        <template #default="{row}">
          <el-button type="primary" size="small" @click="handleUpdate(row)">编辑</el-button>
          <el-button v-if="row.type === 1" type="success" size="small" @click="handleManageSids(row)">管理SID</el-button>
          <el-button type="danger" size="small" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页区域 -->
    <pagination
      v-show="total > 0"
      :total="total"
      :page="listQuery.page"
      :limit="listQuery.size"
      @pagination="handlePagination"
    />

    <!-- 白名单表单对话框 -->
    <el-dialog :title="textMap[dialogStatus]" v-model="dialogFormVisible">
      <el-form ref="dataForm" :rules="rules" :model="temp" label-position="left" label-width="100px">
        <el-form-item label="类型" prop="type">
          <el-select v-model="temp.type" placeholder="请选择白名单类型" :disabled="dialogStatus === 'update'">
            <el-option label="IP白名单" :value="1" />
            <el-option label="规则白名单" :value="2" />
            <el-option label="UID白名单" :value="4" />
            <el-option label="域名白名单" :value="5" />
            <el-option label="URL白名单" :value="6" />
          </el-select>
        </el-form-item>
        <el-form-item :label="getValueLabel(temp.type)" prop="value">
          <el-input v-model="temp.value" :placeholder="getValuePlaceholder(temp.type)" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="temp.description" type="textarea" :rows="3" placeholder="请输入描述信息" />
        </el-form-item>
        <el-form-item label="有效期" prop="expires_at">
          <el-date-picker
            v-model="temp.expires_at"
            type="datetime"
            placeholder="请选择有效期"
          />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="temp.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="dialogFormVisible = false">取消</el-button>
          <el-button type="primary" @click="dialogStatus === 'create' ? createData() : updateData()">确认</el-button>
        </div>
      </template>
    </el-dialog>
    
    <!-- IP-SID关联对话框 -->
    <el-dialog
      title="管理IP-SID关联"
      v-model="sidDialogVisible"
      width="600px"
      @close="closeSidDialog"
    >
      <div class="sid-dialog-content">
        <div class="current-sids">
          <h4>已关联的SID</h4>
          <el-table :data="currentSids" border style="width: 100%">
            <el-table-column prop="sid" label="SID" width="120" />
            <el-table-column prop="description" label="描述" />
            <el-table-column label="操作" width="120" align="center">
              <template #default="{ row }">
                <el-button
                  type="danger"
                  size="small"
                  @click="handleRemoveSid(row)"
                >
                  解除关联
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>
        
        <div class="add-sid-form">
          <h4>添加SID关联</h4>
          <el-form :model="sidForm" :rules="sidRules" ref="sidFormRef" label-width="80px">
            <el-form-item label="选择SID" prop="sidId">
              <el-select
                v-model="sidForm.sidId"
                placeholder="请选择SID"
                filterable
                remote
                reserve-keyword
                :remote-method="loadSidOptions"
                :loading="sidLoading"
                style="width: 100%"
              >
                <el-option
                  v-for="item in sidOptions"
                  :key="item.id"
                  :label="`SID: ${item.value} - ${item.description}`"
                  :value="item.id"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="描述" prop="description">
              <el-input 
                v-model="sidForm.description" 
                type="textarea" 
                :rows="3" 
                placeholder="请输入关联描述信息" 
              />
            </el-form-item>
            <el-form-item label="有效期" prop="expireTime">
              <el-date-picker
                v-model="sidForm.expireTime"
                type="datetime"
                placeholder="请选择有效期"
              />
            </el-form-item>
          </el-form>
          <div class="dialog-footer">
            <el-button @click="handleAddSid" type="primary">添加关联</el-button>
          </div>
        </div>
      </div>
      
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="closeSidDialog">关闭</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { getWhitelist, createWhitelist, updateWhitelist, deleteWhitelist, getSidWhitelist, addIpSidWhitelist, deleteIpSidWhitelist, getIpSidList } from '@/api/whitelist'
import Pagination from '@/components/Pagination/index.vue'
import { formatDate } from '@/utils'

export default {
  name: 'UnifiedWhitelist',
  components: { Pagination },
  data() {
    return {
      list: null,
      total: 0,
      listLoading: true,
      listQuery: {
        page: 1,
        size: 10,
        type: '',
        value: '',
        description: ''
      },
      temp: {
        id: undefined,
        type: 1,
        value: '',
        description: '',
        expires_at: null,
        status: 1
      },
      dialogFormVisible: false,
      dialogStatus: '',
      textMap: {
        update: '编辑白名单',
        create: '新增白名单'
      },
      rules: {
        type: [{ required: true, message: '请选择白名单类型', trigger: 'change' }],
        value: [{ required: true, message: '请输入白名单值', trigger: 'blur' }],
        description: [{ required: true, message: '请输入描述信息', trigger: 'blur' }]
      },
      // IP-SID关联相关
      currentIpId: null,
      currentIpValue: null, // 保存当前IP的值
      sidDialogVisible: false,
      currentSids: [],
      sidOptions: [],
      sidLoading: false,
      sidForm: {
        sidId: null,
        description: '',
        expireTime: null
      },
      sidRules: {
        sidId: [{ required: true, message: '请选择SID', trigger: 'change' }],
        description: [{ required: true, message: '请输入关联描述', trigger: 'blur' }],
        expireTime: [{ required: true, message: '请选择有效期', trigger: 'change' }]
      }
    }
  },
  created() {
    this.getList()
  },
  methods: {
    formatDate,
    getList() {
      this.listLoading = true
      getWhitelist(this.listQuery).then(response => {
        this.list = response.data.whitelists || []
        this.total = response.data.total || 0
        this.listLoading = false
      }).catch(error => {
        console.error('获取白名单列表失败:', error)
        this.listLoading = false
      })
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
    resetTemp() {
      this.temp = {
        id: undefined,
        type: 1,
        value: '',
        description: '',
        expires_at: null,
        status: 1
      }
    },
    handleCreate() {
      this.resetTemp()
      this.dialogStatus = 'create'
      this.dialogFormVisible = true
      this.$nextTick(() => {
        if (this.$refs['dataForm']) {
          this.$refs['dataForm'].clearValidate()
        }
      })
    },
    createData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          const data = {
            ...this.temp,
            value: String(this.temp.value) // 确保值为字符串
          }
          createWhitelist(data).then(() => {
            this.dialogFormVisible = false
            this.$notify({
              title: '成功',
              message: '创建成功',
              type: 'success',
              duration: 2000
            })
            this.getList()
          })
        }
      })
    },
    handleUpdate(row) {
      this.temp = Object.assign({}, row)
      this.dialogStatus = 'update'
      this.dialogFormVisible = true
      this.$nextTick(() => {
        if (this.$refs['dataForm']) {
          this.$refs['dataForm'].clearValidate()
        }
      })
    },
    updateData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          const tempData = {
            ...this.temp,
            value: String(this.temp.value) // 确保值为字符串
          }
          updateWhitelist(tempData.id, tempData).then(() => {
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
      this.$confirm('确认删除该白名单记录吗?', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        deleteWhitelist(row.id).then(() => {
          this.$notify({
            title: '成功',
            message: '删除成功',
            type: 'success',
            duration: 2000
          })
          this.getList()
        })
      })
    },
    // 类型相关方法
    getTypeName(type) {
      const typeMap = {
        1: 'IP',
        2: 'SID',
        4: 'UID',
        5: '域名',
        6: 'URL'
      }
      return typeMap[type] || '未知'
    },
    getTypeTagType(type) {
      const tagTypeMap = {
        1: 'primary',
        2: 'success',
        4: 'warning',
        5: 'info',
        6: 'danger'
      }
      return tagTypeMap[type] || ''
    },
    getValueLabel(type) {
      const labelMap = {
        1: 'IP地址',
        2: '规则SID',
        4: 'UID',
        5: '域名',
        6: 'URL'
      }
      return labelMap[type] || '值'
    },
    getValuePlaceholder(type) {
      const placeholderMap = {
        1: '请输入IP地址',
        2: '请输入规则SID',
        4: '请输入UID',
        5: '请输入域名',
        6: '请输入URL'
      }
      return placeholderMap[type] || '请输入值'
    },
    // IP-SID关联管理
    handleManageSids(row) {
      this.currentIpId = row.id
      this.currentIpValue = row.value // 保存IP值
      this.sidDialogVisible = true
      this.loadCurrentSids()
      // 初始化加载一些SID选项
      this.loadSidOptions('')
    },
    async loadCurrentSids() {
      try {
        // 使用IP值而不是ID来获取关联的SID列表
        const res = await getIpSidList(this.currentIpValue)
        // 后端返回的数据结构是 { sid_list: [...] }
        this.currentSids = Array.isArray(res.data.sid_list) ? res.data.sid_list : []
        console.log('已关联的SID列表:', this.currentSids)
      } catch (error) {
        console.error('加载SID列表失败:', error)
        this.$message.error('加载SID列表失败')
        this.currentSids = []
      }
    },
    async loadSidOptions(query) {
      this.sidLoading = true
      try {
        // 构建查询参数，使用专门的SID接口
        const params = { page: 1, size: 50 }
        if (query && query.trim() !== '') {
          params.description = query.trim()
        }
        
        const res = await getSidWhitelist(params)
        this.sidOptions = Array.isArray(res.data.sid_whitelists) ? res.data.sid_whitelists : []
        console.log('加载的SID选项:', this.sidOptions)
      } catch (error) {
        console.error('加载SID选项失败:', error)
        this.$message.error('加载SID选项失败')
        this.sidOptions = []
      }
      this.sidLoading = false
    },
    async handleAddSid() {
      try {
        await this.$refs.sidFormRef.validate()
        
        // 从选中的SID选项中获取SID值
        const selectedSid = this.sidOptions.find(option => option.id === this.sidForm.sidId)
        if (!selectedSid) {
          this.$message.error('请选择有效的SID')
          return
        }
        
        // 使用IP值和SID值而不是ID
        await addIpSidWhitelist(this.currentIpValue, selectedSid.value, {
          description: this.sidForm.description,
          expireTime: this.sidForm.expireTime
        })
        this.$message.success('添加关联成功')
        this.loadCurrentSids()
        this.resetSidForm()
      } catch (error) {
        console.error('添加关联失败:', error)
        this.$message.error('添加关联失败: ' + (error.message || error))
      }
    },
    resetSidForm() {
      this.sidForm.sidId = null
      this.sidForm.description = ''
      this.sidForm.expireTime = null
      this.sidOptions = []
      if (this.$refs.sidFormRef) {
        this.$refs.sidFormRef.resetFields()
      }
    },
    closeSidDialog() {
      this.sidDialogVisible = false
      this.resetSidForm()
      this.currentIpId = null
      this.currentIpValue = null // 清理IP值
      this.currentSids = []
    },
    async handleRemoveSid(row) {
      try {
        await this.$confirm('确认解除该SID关联?', '提示', {
          type: 'warning'
        })
        // 使用IP值和SID值
        await deleteIpSidWhitelist(this.currentIpValue, row.sid)
        this.$message.success('解除关联成功')
        this.loadCurrentSids()
      } catch (error) {
        if (error !== 'cancel') {
          console.error('解除关联失败:', error)
          this.$message.error('解除关联失败: ' + (error.message || error))
        }
      }
    }
  }
}
</script>

<style scoped>
.filter-container {
  padding: 10px 0;
  margin-bottom: 20px;
}
.filter-item {
  margin-right: 10px;
}
.dialog-footer {
  text-align: right;
  margin-top: 20px;
}
.sid-dialog-content {
  padding: 20px;
}
.current-sids {
  margin-bottom: 20px;
}
.add-sid-form {
  border-top: 1px solid #eee;
  padding-top: 20px;
}
</style>