<template>
  <div class="role-management">
    <!-- 页面标题 -->
    <div class="page-header">
      <h2>角色管理</h2>
      <p>管理系统角色和权限分配</p>
    </div>

    <!-- 搜索和操作栏 -->
    <div class="search-bar">
      <el-form :model="searchForm" inline>
        <el-form-item label="角色名称">
          <el-input
            v-model="searchForm.name"
            placeholder="请输入角色名称"
            clearable
            style="width: 200px"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" placeholder="请选择状态" clearable style="width: 150px">
            <el-option label="全部" :value="0" />
            <el-option label="启用" :value="1" />
            <el-option label="停用" :value="2" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
          <el-button @click="resetSearch">
            <el-icon><Refresh /></el-icon>
            重置
          </el-button>
        </el-form-item>
      </el-form>
    </div>

    <!-- 操作按钮栏 -->
    <div class="action-bar">
      <el-button type="primary" @click="handleCreate">
        <el-icon><Plus /></el-icon>
        创建角色
      </el-button>
      <el-button type="success" @click="handleBatchUpdate" :disabled="!selectedRoles.length">
        <el-icon><Edit /></el-icon>
        批量更新
      </el-button>
      <el-button type="danger" @click="handleBatchDelete" :disabled="!selectedRoles.length">
        <el-icon><Delete /></el-icon>
        批量删除
      </el-button>
      <el-button @click="refreshData">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
    </div>

    <!-- 角色列表 -->
    <div class="table-container">
      <el-table
        v-loading="loading"
        :data="roleList"
        @selection-change="handleSelectionChange"
        stripe
        border
        style="width: 100%"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="name" label="角色名称" width="150" />
        <el-table-column prop="display_name" label="显示名称" width="150" />
        <el-table-column prop="description" label="描述" width="200" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="权限" width="200">
          <template #default="{ row }">
            <el-tag
              v-for="permission in row.permissions"
              :key="permission.id"
              size="small"
              style="margin-right: 5px"
            >
              {{ permission.display_name || permission.name }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="handleView(row)">
              <el-icon><View /></el-icon>
              查看
            </el-button>
            <el-button size="small" type="primary" @click="handleEdit(row)">
              <el-icon><Edit /></el-icon>
              编辑
            </el-button>
            <el-button size="small" type="success" @click="handleAssignPermissions(row)">
              <el-icon><Setting /></el-icon>
              权限
            </el-button>
            <el-button size="small" type="warning" @click="handleToggleStatus(row)">
              <el-icon><Switch /></el-icon>
              {{ row.status === 1 ? '停用' : '启用' }}
            </el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)">
              <el-icon><Delete /></el-icon>
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>

    <!-- 角色表单对话框 -->
    <RoleFormDialog
      v-model="roleFormVisible"
      :role="currentRole"
      :permissions="permissionList"
      @success="handleFormSuccess"
    />

    <!-- 权限分配对话框 -->
    <PermissionAssignDialog
      v-model="permissionAssignVisible"
      :role="currentRole"
      :permissions="permissionList"
      @success="handlePermissionAssignSuccess"
    />

    <!-- 批量更新对话框 -->
    <BatchUpdateDialog
      v-model="batchUpdateVisible"
      :roles="selectedRoles"
      @success="handleBatchUpdateSuccess"
    />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Search,
  Refresh,
  Plus,
  Edit,
  Delete,
  View,
  Setting,
  Switch
} from '@element-plus/icons-vue'
import {
  getRoleList,
  deleteRole,
  updateRoleStatus,
  batchUpdateRoles,
  batchDeleteRoles
} from '@/api/admin'
import { getPermissionList } from '@/api/admin'
import RoleFormDialog from './components/RoleFormDialog.vue'
import PermissionAssignDialog from './components/PermissionAssignDialog.vue'
import BatchUpdateDialog from './components/BatchUpdateDialog.vue'

// 响应式数据
const loading = ref(false)
const roleList = ref([])
const permissionList = ref([])
const selectedRoles = ref([])

// 搜索表单
const searchForm = reactive({
  name: '',
  status: 0
})

// 分页
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

// 对话框控制
const roleFormVisible = ref(false)
const permissionAssignVisible = ref(false)
const batchUpdateVisible = ref(false)
const currentRole = ref(null)

// 计算属性
const hasSelectedRoles = computed(() => selectedRoles.value.length > 0)

// 生命周期
onMounted(() => {
  fetchRoleList()
  fetchPermissionList()
})

// 获取角色列表
const fetchRoleList = async () => {
  try {
    loading.value = true
    const params = {
      page: pagination.page,
      page_size: pagination.pageSize,
      ...searchForm
    }
    
    // 移除值为0的搜索条件
    Object.keys(params).forEach(key => {
      if (params[key] === 0 || params[key] === '') {
        delete params[key]
      }
    })

    const response = await getRoleList(params)
    roleList.value = response.data.roles || []
    pagination.total = response.data.total || 0
  } catch (error) {
    console.error('获取角色列表失败:', error)
    ElMessage.error('获取角色列表失败')
  } finally {
    loading.value = false
  }
}

// 获取权限列表
const fetchPermissionList = async () => {
  try {
    const response = await getPermissionList({ page: 1, page_size: 1000 })
    permissionList.value = response.data.permissions || []
  } catch (error) {
    console.error('获取权限列表失败:', error)
  }
}

// 搜索
const handleSearch = () => {
  pagination.page = 1
  fetchRoleList()
}

// 重置搜索
const resetSearch = () => {
  Object.keys(searchForm).forEach(key => {
    searchForm[key] = key === 'status' ? 0 : ''
  })
  pagination.page = 1
  fetchRoleList()
}

// 刷新数据
const refreshData = () => {
  fetchRoleList()
}

// 分页处理
const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  fetchRoleList()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  fetchRoleList()
}

// 选择处理
const handleSelectionChange = (selection) => {
  selectedRoles.value = selection
}

// 创建角色
const handleCreate = () => {
  currentRole.value = null
  roleFormVisible.value = true
}

// 查看角色
const handleView = (role) => {
  currentRole.value = { ...role }
  roleFormVisible.value = true
}

// 编辑角色
const handleEdit = (role) => {
  currentRole.value = { ...role }
  roleFormVisible.value = true
}

// 删除角色
const handleDelete = async (role) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除角色 "${role.display_name || role.name}" 吗？此操作不可恢复。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await deleteRole(role.id)
    ElMessage.success('删除成功')
    fetchRoleList()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除角色失败:', error)
      ElMessage.error('删除角色失败')
    }
  }
}

// 分配权限
const handleAssignPermissions = (role) => {
  currentRole.value = { ...role }
  permissionAssignVisible.value = true
}

// 切换状态
const handleToggleStatus = async (role) => {
  try {
    const newStatus = role.status === 1 ? 2 : 1
    const statusText = newStatus === 1 ? '启用' : '停用'
    
    await ElMessageBox.confirm(
      `确定要${statusText}角色 "${role.display_name || role.name}" 吗？`,
      `确认${statusText}`,
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await updateRoleStatus(role.id, newStatus)
    ElMessage.success(`${statusText}成功`)
    fetchRoleList()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('状态更新失败:', error)
      ElMessage.error('状态更新失败')
    }
  }
}

// 批量更新
const handleBatchUpdate = () => {
  if (!selectedRoles.value.length) {
    ElMessage.warning('请选择要更新的角色')
    return
  }
  batchUpdateVisible.value = true
}

// 批量删除
const handleBatchDelete = async () => {
  if (!selectedRoles.value.length) {
    ElMessage.warning('请选择要删除的角色')
    return
  }

  try {
    const roleNames = selectedRoles.value.map(role => role.display_name || role.name).join(', ')
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedRoles.value.length} 个角色吗？\n角色：${roleNames}\n此操作不可恢复。`,
      '确认批量删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    const roleIds = selectedRoles.value.map(role => role.id)
    await batchDeleteRoles({ role_ids: roleIds })
    ElMessage.success('批量删除成功')
    selectedRoles.value = []
    fetchRoleList()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('批量删除失败:', error)
      ElMessage.error('批量删除失败')
    }
  }
}

// 表单成功回调
const handleFormSuccess = () => {
  roleFormVisible.value = false
  fetchRoleList()
}

// 权限分配成功回调
const handlePermissionAssignSuccess = () => {
  permissionAssignVisible.value = false
  fetchRoleList()
}

// 批量更新成功回调
const handleBatchUpdateSuccess = () => {
  batchUpdateVisible.value = false
  selectedRoles.value = []
  fetchRoleList()
}

// 状态处理
const getStatusType = (status) => {
  const statusMap = {
    1: 'success',
    2: 'danger'
  }
  return statusMap[status] || 'info'
}

const getStatusText = (status) => {
  const statusMap = {
    1: '启用',
    2: '停用'
  }
  return statusMap[status] || '未知'
}

// 日期格式化
const formatDate = (date) => {
  if (!date) return '-'
  return new Date(date).toLocaleString('zh-CN')
}
</script>

<style scoped>
.role-management {
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0 0 8px 0;
  font-size: 24px;
  font-weight: 600;
  color: #303133;
}

.page-header p {
  margin: 0;
  color: #909399;
  font-size: 14px;
}

.search-bar {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  margin-bottom: 20px;
}

.action-bar {
  margin-bottom: 20px;
}

.action-bar .el-button {
  margin-right: 10px;
}

.table-container {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.pagination {
  padding: 20px;
  text-align: right;
  background: #fff;
}

:deep(.el-table) {
  border-radius: 8px;
}

:deep(.el-table th) {
  background-color: #f5f7fa;
}

:deep(.el-tag) {
  margin-right: 5px;
}
</style> 