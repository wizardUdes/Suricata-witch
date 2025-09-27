<template>
  <el-dialog
    v-model="dialogVisible"
    title="关联角色"
    width="600px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div class="permission-info">
      <p><strong>权限：</strong>{{ permission?.display_name || permission?.name }}</p>
      <p><strong>资源：</strong>{{ permission?.resource }}</p>
      <p><strong>操作：</strong>{{ permission?.action }}</p>
      <p><strong>类型：</strong>{{ getTypeText(permission?.type) }}</p>
      <p><strong>描述：</strong>{{ permission?.description || '无' }}</p>
    </div>

    <el-divider />

    <div class="role-list">
      <h4>关联角色列表</h4>
      
      <div v-if="roleList.length === 0" class="empty-state">
        <el-empty description="暂无关联角色" />
      </div>
      
      <div v-else class="role-items">
        <div
          v-for="role in roleList"
          :key="role.id"
          class="role-item"
        >
          <div class="role-header">
            <span class="role-name">{{ role.display_name || role.name }}</span>
            <el-tag :type="getStatusType(role.status)" size="small">
              {{ getStatusText(role.status) }}
            </el-tag>
          </div>
          <div class="role-desc">{{ role.description || '无描述' }}</div>
          <div class="role-meta">
            <span class="created-at">创建时间：{{ formatDate(role.created_at) }}</span>
          </div>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">关闭</el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, watch } from 'vue'

// Props
const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false
  },
  permission: {
    type: Object,
    default: null
  },
  roles: {
    type: Array,
    default: () => []
  }
})

// Emits
const emit = defineEmits(['update:modelValue'])

// 响应式数据
const dialogVisible = ref(false)
const roleList = ref([])

// 监听器
watch(
  () => props.modelValue,
  (val) => {
    dialogVisible.value = val
    if (val) {
      roleList.value = props.roles || []
    }
  }
)

watch(dialogVisible, (val) => {
  emit('update:modelValue', val)
})

// 关闭对话框
const handleClose = () => {
  dialogVisible.value = false
}

// 类型处理
const getTypeText = (type) => {
  const typeMap = {
    1: '菜单',
    2: 'API',
    3: '按钮'
  }
  return typeMap[type] || '未知'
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
.permission-info {
  margin-bottom: 20px;
}

.permission-info p {
  margin: 8px 0;
  color: #606266;
}

.role-list h4 {
  margin: 0 0 16px 0;
  color: #303133;
  font-size: 16px;
}

.empty-state {
  text-align: center;
  padding: 40px 0;
}

.role-items {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-height: 400px;
  overflow-y: auto;
}

.role-item {
  padding: 16px;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  background-color: #fafafa;
}

.role-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.role-name {
  font-weight: 500;
  color: #303133;
  font-size: 14px;
}

.role-desc {
  color: #606266;
  font-size: 13px;
  margin-bottom: 8px;
  line-height: 1.4;
}

.role-meta {
  color: #909399;
  font-size: 12px;
}

.created-at {
  color: #909399;
}

.dialog-footer {
  text-align: right;
}

:deep(.el-divider) {
  margin: 20px 0;
}
</style> 