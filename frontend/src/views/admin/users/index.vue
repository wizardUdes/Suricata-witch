<template>
  <div class="user-management">
    <!-- 页面标题 -->
    <div class="page-header">
      <h2>用户管理</h2>
      <p>管理系统用户账号、角色和权限</p>
    </div>

    <!-- 搜索和操作栏 -->
    <div class="search-bar">
      <el-form :model="searchForm" inline>
        <el-form-item label="用户名">
          <el-input
            v-model="searchForm.username"
            placeholder="请输入用户名"
            clearable
            style="width: 200px"
          />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input
            v-model="searchForm.email"
            placeholder="请输入邮箱"
            clearable
            style="width: 200px"
          />
        </el-form-item>
        <el-form-item label="真实姓名">
          <el-input
            v-model="searchForm.real_name"
            placeholder="请输入真实姓名"
            clearable
            style="width: 200px"
          />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="searchForm.status" placeholder="请选择状态" clearable style="width: 150px">
            <el-option label="全部" :value="0" />
            <el-option label="未激活" :value="1" />
            <el-option label="激活" :value="2" />
            <el-option label="锁定" :value="3" />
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
        创建用户
      </el-button>
      <el-button type="success" @click="handleBatchUpdate" :disabled="!selectedUsers.length">
        <el-icon><Edit /></el-icon>
        批量更新
      </el-button>
      <el-button type="danger" @click="handleBatchDelete" :disabled="!selectedUsers.length">
        <el-icon><Delete /></el-icon>
        批量删除
      </el-button>
      <el-button @click="refreshData">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
      <!-- 测试按钮 -->
      <el-button type="warning" @click="testClick">
        <el-icon><View /></el-icon>
        测试点击
      </el-button>
    </div>

    <!-- 用户列表 -->
    <div class="table-container">
      <el-table
        v-loading="loading"
        :data="userList"
        @selection-change="handleSelectionChange"
        stripe
        border
        style="width: 100%"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="username" label="用户名" width="120" />
        <el-table-column prop="email" label="邮箱" width="200" />
        <el-table-column prop="real_name" label="真实姓名" width="120" />
        <el-table-column prop="phone" label="电话" width="120" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="角色" width="200">
          <template #default="{ row }">
            <el-tag
              v-for="role in row.roles"
              :key="role.id"
              size="small"
              style="margin-right: 5px"
            >
              {{ role.display_name || role.name }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="last_login_at" label="最后登录" width="180">
          <template #default="{ row }">
            {{ formatDate(row.last_login_at) }}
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
            <el-button size="small" type="warning" @click="handleChangePassword(row)">
              <el-icon><Key /></el-icon>
              改密
            </el-button>
            <el-button size="small" type="success" @click="handleAssignRoles(row)">
              <el-icon><UserFilled /></el-icon>
              角色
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

    <!-- 用户表单对话框 -->
    <UserFormDialog
      v-model="userFormVisible"
      :user="currentUser"
      :roles="roleList"
      @success="handleFormSuccess"
    />

    <!-- 角色分配对话框 -->
    <RoleAssignDialog
      v-model="roleAssignVisible"
      :user="currentUser"
      :roles="roleList"
      @success="handleRoleAssignSuccess"
    />

    <!-- 密码修改对话框 -->
    <PasswordDialog
      v-model="passwordVisible"
      :user="currentUser"
      @success="handlePasswordSuccess"
    />

    <!-- 批量更新对话框 -->
    <BatchUpdateDialog
      v-model="batchUpdateVisible"
      :users="selectedUsers"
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
  Key,
  UserFilled
} from '@element-plus/icons-vue'
import {
  getUserList,
  deleteUser,
  updateUserStatus,
  batchUpdateUsers,
  batchDeleteUsers
} from '@/api/admin'
import { getRoleList } from '@/api/admin'
import UserFormDialog from './components/UserFormDialog.vue'
import RoleAssignDialog from './components/RoleAssignDialog.vue'
import PasswordDialog from './components/PasswordDialog.vue'
import BatchUpdateDialog from './components/BatchUpdateDialog.vue'

// 响应式数据
const loading = ref(false)
const userList = ref([])
const roleList = ref([])
const selectedUsers = ref([])

// 搜索表单
const searchForm = reactive({
  username: '',
  email: '',
  real_name: '',
  status: 0
})

// 分页
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

// 对话框控制
const userFormVisible = ref(false)
const roleAssignVisible = ref(false)
const passwordVisible = ref(false)
const batchUpdateVisible = ref(false)
const currentUser = ref(null)

// 计算属性
const hasSelectedUsers = computed(() => selectedUsers.value.length > 0)

// 生命周期
onMounted(() => {
  fetchUserList()
  fetchRoleList()
})

// 获取用户列表
const fetchUserList = async () => {
  try {
    console.log('开始获取用户列表...')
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

    console.log('请求参数:', params)
    console.log('API URL: /v1/admin/users')
    
    const response = await getUserList(params)
    console.log('API响应:', response)
    
    userList.value = response.data.users || []
    pagination.total = response.data.total || 0
    
    console.log('用户列表数据:', userList.value)
    console.log('总数:', pagination.total)
  } catch (error) {
    console.error('获取用户列表失败:', error)
    console.error('错误详情:', error.response || error.message)
    ElMessage.error('获取用户列表失败')
  } finally {
    loading.value = false
  }
}

// 获取角色列表
const fetchRoleList = async () => {
  try {
    console.log('开始获取角色列表...')
    const response = await getRoleList({ page: 1, page_size: 1000 })
    console.log('角色列表API响应:', response)
    roleList.value = response.data.roles || []
    console.log('角色列表数据:', roleList.value)
  } catch (error) {
    console.error('获取角色列表失败:', error)
    console.error('角色列表错误详情:', error.response || error.message)
  }
}

// 搜索
const handleSearch = () => {
  pagination.page = 1
  fetchUserList()
}

// 重置搜索
const resetSearch = () => {
  Object.keys(searchForm).forEach(key => {
    searchForm[key] = key === 'status' ? 0 : ''
  })
  pagination.page = 1
  fetchUserList()
}

// 刷新数据
const refreshData = () => {
  fetchUserList()
}

// 分页处理
const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  fetchUserList()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  fetchUserList()
}

// 选择处理
const handleSelectionChange = (selection) => {
  selectedUsers.value = selection
}

// 创建用户
const handleCreate = () => {
  console.log('handleCreate called')
  console.log('current userFormVisible before:', userFormVisible.value)
  currentUser.value = null
  userFormVisible.value = true
  console.log('current userFormVisible after:', userFormVisible.value)
  console.log('currentUser:', currentUser.value)
}

// 查看用户
const handleView = (user) => {
  currentUser.value = { ...user }
  userFormVisible.value = true
}

// 编辑用户
const handleEdit = (user) => {
  currentUser.value = { ...user }
  userFormVisible.value = true
}

// 删除用户
const handleDelete = async (user) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除用户 "${user.username}" 吗？此操作不可恢复。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await deleteUser(user.id)
    ElMessage.success('删除成功')
    fetchUserList()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除用户失败:', error)
      ElMessage.error('删除用户失败')
    }
  }
}

// 分配角色
const handleAssignRoles = (user) => {
  currentUser.value = { ...user }
  roleAssignVisible.value = true
}

// 修改密码
const handleChangePassword = (user) => {
  currentUser.value = { ...user }
  passwordVisible.value = true
}

// 批量更新
const handleBatchUpdate = () => {
  if (!selectedUsers.value.length) {
    ElMessage.warning('请选择要更新的用户')
    return
  }
  batchUpdateVisible.value = true
}

// 批量删除
const handleBatchDelete = async () => {
  if (!selectedUsers.value.length) {
    ElMessage.warning('请选择要删除的用户')
    return
  }

  try {
    const usernames = selectedUsers.value.map(user => user.username).join(', ')
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedUsers.value.length} 个用户吗？\n用户：${usernames}\n此操作不可恢复。`,
      '确认批量删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    const userIds = selectedUsers.value.map(user => user.id)
    await batchDeleteUsers({ user_ids: userIds })
    ElMessage.success('批量删除成功')
    selectedUsers.value = []
    fetchUserList()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('批量删除失败:', error)
      ElMessage.error('批量删除失败')
    }
  }
}

// 表单成功回调
const handleFormSuccess = () => {
  userFormVisible.value = false
  fetchUserList()
}

// 角色分配成功回调
const handleRoleAssignSuccess = () => {
  roleAssignVisible.value = false
  fetchUserList()
}

// 密码修改成功回调
const handlePasswordSuccess = () => {
  passwordVisible.value = false
  ElMessage.success('密码修改成功')
}

// 批量更新成功回调
const handleBatchUpdateSuccess = () => {
  batchUpdateVisible.value = false
  selectedUsers.value = []
  fetchUserList()
}

// 状态处理
const getStatusType = (status) => {
  const statusMap = {
    0: 'info',
    1: 'success',
    2: 'warning',
    3: 'danger'
  }
  return statusMap[status] || 'info'
}

const getStatusText = (status) => {
  const statusMap = {
    0: '未激活',
    1: '激活',
    2: '锁定',
    3: '停用'
  }
  return statusMap[status] || '未知'
}

// 日期格式化
const formatDate = (date) => {
  if (!date) return '-'
  return new Date(date).toLocaleString('zh-CN')
}

// 测试点击事件
const testClick = () => {
  ElMessage.success('测试点击成功！')
}
</script>

<style scoped>
.user-management {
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