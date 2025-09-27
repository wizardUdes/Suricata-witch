<template>
  <div class="page-container">
    <!-- 页面标题区域 -->
    <div class="page-header">
      <div class="header-content">
        <h1 class="page-title">
          <el-icon class="title-icon"><Folder /></el-icon>
          规则分类管理
        </h1>
        <p class="page-subtitle">管理和组织规则分类结构</p>
      </div>
      <div class="header-actions">
        <el-button type="primary" @click="handleAdd" class="btn-gradient-primary">
          <el-icon><Plus /></el-icon>
          添加分类
        </el-button>
      </div>
    </div>

    <!-- 导航组件 -->
    <div class="nav-section">
      <RuleNav active="categories" />
    </div>

    <!-- 表格区域 -->
    <div class="table-container">
      <div class="table-header">
        <h3 class="table-title">
          <el-icon><List /></el-icon>
          分类列表
        </h3>
        <span class="section-subtitle">共 {{ total }} 个分类</span>
      </div>
      <el-table
        v-loading="loading"
        :data="categoryList"
        style="width: 100%"
      >
        <el-table-column prop="name" label="分类名称" />
        <el-table-column prop="description" label="描述" show-overflow-tooltip />
        <el-table-column prop="parentId" label="父分类ID" width="100">
          <template #default="{row}">
            <span v-if="row.parentId">{{ row.parentId }}</span>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="180">
          <template #default="{row}">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="是否启用" width="120">
          <template #default="{row}">
            <el-switch
              v-model="row.enabled"
              active-color="#ff4949"
              inactive-color="#13ce66"
              active-text="启用"
              inactive-text="禁用"
              @change="handleFilterChange(row)"
            />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{row}">
            <el-button size="small" type="primary" @click="handleEdit(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 分页区域 -->
    <pagination
      v-show="total > 0"
      :total="total"
      :page="currentPage"
      :limit="pageSize"
      @pagination="handlePagination"
    />

    <!-- 分类表单对话框 -->
    <el-dialog :title="dialogTitle" v-model="dialogVisible" width="500px">
      <el-form :model="form" :rules="rules" ref="form" label-width="100px">
        <el-form-item label="分类名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入分类名称" />
        </el-form-item>
        <el-form-item label="分类描述" prop="description">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="请输入分类描述" />
        </el-form-item>
        <el-form-item label="父分类">
          <el-select v-model="form.parentId" clearable placeholder="请选择父分类">
            <el-option
              v-for="item in parentOptions"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm">确定</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import {
  getCategories,
  createCategory,
  updateCategory,
  deleteCategory,
  enableCategory,
  disableCategory
} from '@/api/ruleCategories'
import { formatDate } from '@/utils/index'
import RuleNav from '@/components/RuleNav/index.vue'
import Pagination from '@/components/Pagination/index.vue'

export default {
  name: 'RuleCategories',
  components: { 
    RuleNav,
    Pagination 
  },
  data() {
    return {
      loading: false,
      categoryList: [],
      total: 0,
      currentPage: 1,
      pageSize: 10,
      listQuery: {
        page: 1,
        size: 10,
      },
      // 父分类选项
      parentOptions: [],
      // 对话框相关数据
      dialogVisible: false,
      dialogTitle: '',
      form: {
        id: null,
        name: '',
        description: '',
        parentId: null
      },
      rules: {
        name: [
          { required: true, message: '请输入分类名称', trigger: 'blur' },
          { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' }
        ],
        description: [
          { max: 200, message: '长度不能超过 200 个字符', trigger: 'blur' }
        ]
      },
    }
  },
  created() {
    this.getList()
    this.getFilterList()
    this.getParentOptions()
  },
  methods: {
    formatDate,
    
    // 获取分类列表
    getList() {
      this.loading = true
      const params = {
        page: this.currentPage, 
        size: this.pageSize
      }
      getCategories(params).then(response => {
        this.categoryList = response.data.categories || []
        this.total = response.data.total || 0
        this.loading = false
      }).catch(() => {
        this.loading = false
      })
    },
    
    // 获取过滤列表
    getFilterList() {
      this.filterLoading = true
      // 获取所有分类
      getCategories().then(response => {
        this.filterList = response.data.categories || response.data || []
        // 获取过滤配置
        getCategoryFilters().then(filterResponse => {
          this.categoryFilters = filterResponse.data || {}
          this.filterLoading = false
        }).catch(() => {
          this.filterLoading = false
        })
      }).catch(() => {
        this.filterLoading = false
      })
    },
    
    // 获取父分类选项
    getParentOptions() {
      getCategories().then(response => {
        this.parentOptions = response.data.categories || response.data || []
      })
    },
    
    // 处理页码变化
    handleSizeChange(size) {
      this.pageSize = size
      this.currentPage = 1 // 重置到第一页
      this.getList()
    },
    
    // 处理页数变化
    handleCurrentChange(page) {
      this.currentPage = page
      this.getList()
    },
    
    // 处理分页变化
    handlePagination(paginationData) {
      this.currentPage = paginationData.page
      this.pageSize = paginationData.limit
      this.getList()
    },
    
    // 添加分类
    handleAdd() {
      this.dialogTitle = '添加分类'
      this.form = {
        id: null,
        name: '',
        description: '',
        parentId: null
      }
      this.dialogVisible = true
      this.$nextTick(() => {
        this.$refs.form && this.$refs.form.clearValidate()
      })
    },
    
    // 编辑分类
    handleEdit(row) {
      this.dialogTitle = '编辑分类'
      this.form = {
        id: row.id,
        name: row.name,
        description: row.description,
        parentId: row.parentId
      }
      this.dialogVisible = true
      this.$nextTick(() => {
        this.$refs.form && this.$refs.form.clearValidate()
      })
    },
    
    // 删除分类
    handleDelete(row) {
      this.$confirm(`确认删除分类 ${row.name} 吗？`, '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        deleteCategory(row.id).then(response => {
          this.$message.success(response.message || '删除成功')
          this.getList()
          this.getFilterList()
          this.getParentOptions()
        }).catch(error => {
          this.$message.error('删除失败：' + (error.message || '未知错误'))
        })
      }).catch(() => {})
    },
    
    // 提交表单
    submitForm() {
      this.$refs.form.validate(valid => {
        if (valid) {
          if (this.form.id) {
            // 更新
            updateCategory(this.form.id, this.form).then(response => {
              this.$message.success(response.message || '更新成功')
              this.dialogVisible = false
              this.getList()
              this.getFilterList()
              this.getParentOptions()
            }).catch(error => {
              this.$message.error('更新失败：' + (error.message || '未知错误'))
            })
          } else {
            // 创建
            createCategory(this.form).then(response => {
              this.$message.success(response.message || '创建成功')
              this.dialogVisible = false
              this.getList()
              this.getFilterList()
              this.getParentOptions()
            }).catch(error => {
              this.$message.error('创建失败：' + (error.message || '未知错误'))
            })
          }
        }
      })
    },
    
    // 保存过滤配置
    saveFilters() {
      this.filterLoading = true
      saveCategoryFilters(this.categoryFilters).then(response => {
        this.$message.success(response.message || '保存成功')
        this.filterLoading = false
      }).catch(error => {
        this.$message.error('保存失败：' + (error.message || '未知错误'))
        this.filterLoading = false
      })
    },
    // 处理状态变更
    handleStatusChange(row) {
      const action = row.enabled ? 'enable' : 'disable'
      const actionFn = row.enabled ? enableCategory : disableCategory
      
      actionFn(row.id).then(response => {
        this.$message.success(`${row.enabled ? '启用' : '禁用'}成功`)
      }).catch(error => {
        row.enabled = !row.enabled // 恢复状态
        this.$message.error(`${row.enabled ? '启用' : '禁用'}失败：${error.message || '未知错误'}`)
      })
    },
    // 处理过滤状态变更
    handleFilterChange(row) {
      const isFiltered = row.enabled
      const actionFn = isFiltered ? enableCategory : disableCategory
      
      actionFn(row.id).then(response => {
        this.$message.success(`${isFiltered ? '启用' : '禁用'}过滤成功`)
        row.enabled = isFiltered // 更新本地状态
      }).catch(error => {
        row.enabled = !isFiltered // 恢复状态
        this.$message.error(`操作失败：${error.message || '未知错误'}`)
      })
    }
  }
}
</script>

<style scoped>
.rule-categories-container {
  padding: 20px;
}

.pagination-container {
  margin-top: 20px;
  text-align: right;
}
</style>