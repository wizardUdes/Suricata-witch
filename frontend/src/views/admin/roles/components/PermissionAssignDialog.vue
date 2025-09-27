<template>
  <el-dialog
    v-model="dialogVisible"
    title="分配权限"
    width="700px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div class="role-info">
      <p><strong>角色：</strong>{{ role?.display_name || role?.name }}</p>
      <p><strong>描述：</strong>{{ role?.description || '无' }}</p>
    </div>

    <el-divider />

    <div class="permission-assignment">
      <h4>选择权限</h4>
      
      <!-- 权限类型筛选 -->
      <div class="filter-bar">
        <el-select v-model="filterType" placeholder="权限类型" clearable style="width: 150px">
          <el-option label="全部" :value="0" />
          <el-option label="菜单" :value="1" />
          <el-option label="API" :value="2" />
          <el-option label="按钮" :value="3" />
        </el-select>
        <el-input
          v-model="filterKeyword"
          placeholder="搜索权限名称或资源"
          style="width: 250px; margin-left: 10px"
          clearable
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
      </div>

      <!-- 权限列表 -->
      <el-checkbox-group v-model="selectedPermissions" class="permission-list">
        <el-checkbox
          v-for="permission in filteredPermissions"
          :key="permission.id"
          :label="permission.id"
          :disabled="permission.status !== 1"
        >
          <div class="permission-item">
            <div class="permission-header">
              <span class="permission-name">{{ permission.display_name || permission.name }}</span>
              <el-tag :type="getTypeType(permission.type)" size="small">
                {{ getTypeText(permission.type) }}
              </el-tag>
            </div>
            <div class="permission-details">
              <span class="resource">{{ permission.resource }}</span>
              <span class="separator">:</span>
              <span class="action">{{ permission.action }}</span>
            </div>
            <div class="permission-desc">{{ permission.description || '无描述' }}</div>
            <el-tag
              v-if="permission.status !== 1"
              size="small"
              type="danger"
            >
              已停用
            </el-tag>
          </div>
        </el-checkbox>
      </el-checkbox-group>
    </div>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="loading">
          确定
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, computed, watch, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import { assignPermissions } from '@/api/admin'

// Props
const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false
  },
  role: {
    type: Object,
    default: null
  },
  permissions: {
    type: Array,
    default: () => []
  }
})

// Emits
const emit = defineEmits(['update:modelValue', 'success'])

// 响应式数据
const dialogVisible = ref(false)
const loading = ref(false)
const selectedPermissions = ref([])
const filterType = ref(0)
const filterKeyword = ref('')

// 计算属性
const filteredPermissions = computed(() => {
  let filtered = props.permissions

  // 类型筛选
  if (filterType.value !== 0) {
    filtered = filtered.filter(p => p.type === filterType.value)
  }

  // 关键词筛选
  if (filterKeyword.value) {
    const keyword = filterKeyword.value.toLowerCase()
    filtered = filtered.filter(p => 
      p.name.toLowerCase().includes(keyword) ||
      p.display_name?.toLowerCase().includes(keyword) ||
      p.resource.toLowerCase().includes(keyword) ||
      p.action.toLowerCase().includes(keyword)
    )
  }

  return filtered
})

// 监听器
watch(
  () => props.modelValue,
  (val) => {
    dialogVisible.value = val
    if (val) {
      nextTick(() => {
        initPermissions()
      })
    }
  }
)

watch(dialogVisible, (val) => {
  emit('update:modelValue', val)
})

// 初始化权限选择
const initPermissions = () => {
  if (props.role && props.role.permissions) {
    selectedPermissions.value = props.role.permissions.map(p => p.id)
  } else {
    selectedPermissions.value = []
  }
}

// 提交权限分配
const handleSubmit = async () => {
  try {
    loading.value = true
    
    await assignPermissions(props.role.id, selectedPermissions.value)
    
    ElMessage.success('权限分配成功')
    emit('success')
  } catch (error) {
    console.error('权限分配失败:', error)
    ElMessage.error('权限分配失败，请重试')
  } finally {
    loading.value = false
  }
}

// 关闭对话框
const handleClose = () => {
  dialogVisible.value = false
}

// 类型处理
const getTypeType = (type) => {
  const typeMap = {
    1: 'primary',
    2: 'success',
    3: 'warning'
  }
  return typeMap[type] || 'info'
}

const getTypeText = (type) => {
  const typeMap = {
    1: '菜单',
    2: 'API',
    3: '按钮'
  }
  return typeMap[type] || '未知'
}
</script>

<style scoped>
.role-info {
  margin-bottom: 20px;
}

.role-info p {
  margin: 8px 0;
  color: #606266;
}

.permission-assignment h4 {
  margin: 0 0 16px 0;
  color: #303133;
  font-size: 16px;
}

.filter-bar {
  margin-bottom: 20px;
  display: flex;
  align-items: center;
}

.permission-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-height: 400px;
  overflow-y: auto;
}

.permission-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 12px;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  background-color: #fafafa;
}

.permission-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.permission-name {
  font-weight: 500;
  color: #303133;
  font-size: 14px;
}

.permission-details {
  color: #606266;
  font-size: 12px;
  font-family: monospace;
}

.resource {
  color: #409eff;
}

.separator {
  margin: 0 4px;
  color: #909399;
}

.action {
  color: #67c23a;
}

.permission-desc {
  color: #909399;
  font-size: 12px;
  line-height: 1.4;
}

.dialog-footer {
  text-align: right;
}

:deep(.el-checkbox) {
  margin-right: 0;
  margin-bottom: 0;
}

:deep(.el-checkbox__label) {
  width: 100%;
}

:deep(.el-checkbox__input.is-disabled + .el-checkbox__label) {
  color: #c0c4cc;
}

:deep(.el-divider) {
  margin: 20px 0;
}
</style> 