<template>
  <div class="app-container">
    <!-- 搜索和操作区域 -->
    <div class="filter-container">
      <el-input v-model="listQuery.description" placeholder="描述关键词" style="width: 200px" class="filter-item" @keyup.enter="handleFilter" />
      <el-button class="filter-item" type="primary" icon="el-icon-search" @click="handleFilter">搜索</el-button>
      <el-button class="filter-item" type="primary" icon="el-icon-plus" @click="handleCreate">新增sid白名单</el-button>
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
      <el-table-column label="规则SID" prop="value" align="center" width="120" />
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
      <el-table-column label="操作" align="center" width="200" class-name="small-padding fixed-width">
        <template #default="{row}">
          <el-button type="primary" size="small" @click="handleUpdate(row)">编辑</el-button>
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
        <el-form-item label="规则SID" prop="sid">
          <el-input v-model.number="temp.sid" type="number" placeholder="请输入规则SID" />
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
  </div>
</template>

<script>
import { getSidWhitelist, getSidWhitelistDetail, createSidWhitelist, updateSidWhitelist, deleteSidWhitelist } from '@/api/whitelist'
import Pagination from '@/components/Pagination/index.vue'
import { formatDate } from '@/utils'

export default {
  name: 'SidWhitelist',
  components: { Pagination },
  data() {
    return {
      list: null,
      total: 0,
      listLoading: true,
      listQuery: {
        page: 0,
        size: 10,
        description: ''
      },
      temp: {
        id: undefined,
        sid: undefined,
        description: ''
      },
      dialogFormVisible: false,
      dialogStatus: '',
      textMap: {
        update: '编辑SID白名单',
        create: '新增SID白名单'
      },
      rules: {
        sid: [{ required: true, message: '请输入规则SID', trigger: 'blur' },
          { pattern: /^\d+$/, message: 'SID必须为数字', trigger: 'blur' }],
        description: [{ required: true, message: '请输入描述信息', trigger: 'blur' }]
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
      getSidWhitelist(this.listQuery).then(response => {
        this.list = response.data.sid_whitelists || []
        this.total = response.data.total || 0
        this.listLoading = false
      }).catch(error => {
        console.error('获取SID白名单列表失败:', error)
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
        sid: undefined,
        description: ''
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
          // 确保sid字段为字符串类型
          const data = {
            ...this.temp,
            sid: String(this.temp.sid)
          }
          createSidWhitelist(data).then(() => {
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
        this.$refs['dataForm'].clearValidate()
      })
    },
    updateData() {
      this.$refs['dataForm'].validate((valid) => {
        if (valid) {
          // 确保sid字段为字符串类型
          const tempData = {
            ...this.temp,
            sid: String(this.temp.sid)
          }
          updateSidWhitelist(tempData.id, tempData).then(() => {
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
        deleteSidWhitelist(row.id).then(() => {
          this.$notify({
            title: '成功',
            message: '删除成功',
            type: 'success',
            duration: 2000
          })
          this.getList()
        })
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
</style>