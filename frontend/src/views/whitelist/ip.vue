<template>
  <div class="app-container">
    <!-- 搜索和操作区域 -->
    <div class="filter-container">
      <el-input v-model="listQuery.ip" placeholder="IP地址" style="width: 200px" class="filter-item" @keyup.enter="handleFilter" />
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
      <!-- <el-table-column label="ID" prop="id" align="center" width="80" /> -->
      <el-table-column label="IP地址" prop="value" align="center" width="150" />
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
      <el-table-column label="操作" align="center" width="250" class-name="small-padding fixed-width">
        <template #default="{row}">
          <el-button type="primary" size="small" @click="handleUpdate(row)">编辑</el-button>
          <el-button type="success" size="small" @click="handleManageSids(row)">管理SID</el-button>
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
        <el-form-item label="IP地址" prop="ip">
          <el-input v-model="temp.ip" placeholder="请输入IP地址" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="temp.description" type="textarea" :rows="3" placeholder="请输入描述信息" />
        </el-form-item>
        <el-form-item label="有效期" prop="expireTime">
              <el-date-picker
                v-model="temp.expireTime"
                type="datetime"
                placeholder="请选择有效期"
              />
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
                :remote-method="loadSidOptions"
                :loading="sidLoading"
              >
                <el-option
                  v-for="item in sidOptions"
                  :key="item.id"
                  :label="'sid:' + item.sid + ',描述:' + item.description"
                  :value="item.id"
                />
              </el-select>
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
import { getIpWhitelist, getIpWhitelistDetail, createIpWhitelist, updateIpWhitelist, deleteIpWhitelist, addIpSidWhitelist, deleteIpSidWhitelist, getIpSidList,getSidWhitelist } from '@/api/whitelist'
import Pagination from '@/components/Pagination/index.vue'
import { formatDate } from '@/utils'

export default {
  name: 'IpWhitelist',
  components: { Pagination },
  data() {
    return {
      list: null,
      total: 0,
      listLoading: true,
      listQuery: {
        page: 0,
        size: 10,
        ip: '',
        description: ''
      },
      temp: {
        id: undefined,
        ip: '',
        description: ''
      },
      dialogFormVisible: false,
      dialogStatus: '',
      textMap: {
        update: '编辑IP白名单',
        create: '新增IP白名单'
      },
      rules: {
        ip: [{ required: true, message: '请输入IP地址', trigger: 'blur' },
          { pattern: /^((25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$/, message: 'IP地址格式不正确', trigger: 'blur' }],
        description: [{ required: true, message: '请输入描述信息', trigger: 'blur' }]
      },
      // 添加以下 SID 管理相关的属性
      currentIpId: null,
      sidDialogVisible: false,
      currentSids: [], // 确保初始化为数组
      sidOptions: [], // 确保初始化为数组
      sidLoading: false,
      sidForm: {
        sidId: null,
        expireTime: null
      },
      sidRules: {
        sidId: [{ required: true, message: '请选择SID', trigger: 'change' }],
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
      getIpWhitelist(this.listQuery).then(response => {
        this.list = response.data.ip_whitelists || []
        this.total = response.data.total || 0
        this.listLoading = false
      }).catch(error => {
        console.error('获取IP白名单列表失败:', error)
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
        ip: '',
        description: ''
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
          createIpWhitelist(this.temp).then(() => {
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
          const tempData = Object.assign({}, this.temp)
          updateIpWhitelist(tempData.id, tempData).then(() => {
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
        deleteIpWhitelist(row.id).then(() => {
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
    // 打开SID管理对话框
    handleManageSids(row) {
      this.currentIpId = row.id
      this.sidDialogVisible = true
      this.loadCurrentSids()
    },
    
    // 加载当前IP关联的SID列表
    async loadCurrentSids() {
      try {
        const res = await getIpSidList(this.currentIpId)
        // 确保返回的数据是数组格式
        this.currentSids = Array.isArray(res.data) ? res.data : (res.data?.sids || [])
      } catch (error) {
        console.error('加载SID列表失败:', error)
        this.$message.error('加载SID列表失败')
        this.currentSids = []
      }
    },
    
    // 加载SID选项
    async loadSidOptions(query) {
      if (query !== '') {
        this.sidLoading = true
        try {
          const res = await getSidWhitelist({ description: query })
          // 确保返回的数据是数组格式
          this.sidOptions = Array.isArray(res.data) ? res.data : (res.data?.sid_whitelists || res.data?.content || [])
        } catch (error) {
          console.error('加载SID选项失败:', error)
          this.$message.error('加载SID选项失败')
          this.sidOptions = []
        }
        this.sidLoading = false
      } else {
        this.sidOptions = []
      }
    },
    
    // 添加SID关联
    async handleAddSid() {
      try {
        await this.$refs.sidFormRef.validate()
        await addIpSidWhitelist(this.currentIpId, this.sidForm.sidId, {
          expireTime: this.sidForm.expireTime
        })
        this.$message.success('添加关联成功')
        this.loadCurrentSids()
        this.resetSidForm()
      } catch (error) {
        this.$message.error('添加关联失败')
      }
    },
    
    // 重置SID表单
    resetSidForm() {
      this.sidForm.sidId = null
      this.sidForm.expireTime = null
      this.sidOptions = []
      if (this.$refs.sidFormRef) {
        this.$refs.sidFormRef.resetFields()
      }
    },
    
    // 关闭SID对话框
    closeSidDialog() {
      this.sidDialogVisible = false
      this.resetSidForm()
      this.currentIpId = null
      this.currentSids = []
    },
    
    // 解除SID关联
    async handleRemoveSid(row) {
      try {
        await this.$confirm('确认解除该SID关联?', '提示', {
          type: 'warning'
        })
        // 修复：使用正确的参数，row.sid是SID值，不是ID
        await deleteIpSidWhitelist(this.currentIpId, row.sid)
        this.$message.success('解除关联成功')
        this.loadCurrentSids()
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('解除关联失败: ' + (error.message || error))
        }
      }
    }
  }
}
</script>

<style scoped>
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

.dialog-footer {
  margin-top: 20px;
  text-align: right;
}
</style>