<template>
  <el-dialog
    v-model="dialogVisible"
    title="分配角色"
    width="500px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div class="user-info">
      <p><strong>用户：</strong>{{ user?.username }}</p>
      <p><strong>邮箱：</strong>{{ user?.email }}</p>
    </div>

    <el-divider />

    <div class="role-assignment">
      <h4>选择角色</h4>
      <el-checkbox-group v-model="selectedRoles" class="role-list">
        <el-checkbox
          v-for="role in availableRoles"
          :key="role.id"
          :label="role.id"
          :disabled="role.status !== 1"
        >
          <div class="role-item">
            <span class="role-name">{{ role.display_name || role.name }}</span>
            <span class="role-desc">{{ role.description }}</span>
            <el-tag
              v-if="role.status !== 1"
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
import { assignRoles } from '@/api/admin'

// Props
const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false
  },
  user: {
    type: Object,
    default: null
  },
  roles: {
    type: Array,
    default: () => []
  }
})

// Emits
const emit = defineEmits(['update:modelValue', 'success'])

// 响应式数据
const dialogVisible = ref(false)
const loading = ref(false)
const selectedRoles = ref([])

// 计算属性
const availableRoles = computed(() => {
  return props.roles.filter(role => role.status === 1)
})

// 监听器
watch(
  () => props.modelValue,
  (val) => {
    dialogVisible.value = val
    if (val) {
      nextTick(() => {
        initRoles()
      })
    }
  }
)

watch(dialogVisible, (val) => {
  emit('update:modelValue', val)
})

// 初始化角色选择
const initRoles = () => {
  if (props.user && props.user.roles) {
    selectedRoles.value = props.user.roles.map(role => role.id)
  } else {
    selectedRoles.value = []
  }
}

// 提交角色分配
const handleSubmit = async () => {
  try {
    loading.value = true
    
    await assignRoles(props.user.id, selectedRoles.value)
    
    ElMessage.success('角色分配成功')
    emit('success')
  } catch (error) {
    console.error('角色分配失败:', error)
    ElMessage.error('角色分配失败，请重试')
  } finally {
    loading.value = false
  }
}

// 关闭对话框
const handleClose = () => {
  dialogVisible.value = false
}
</script>

<style scoped>
.user-info {
  margin-bottom: 20px;
}

.user-info p {
  margin: 8px 0;
  color: #606266;
}

.role-assignment h4 {
  margin: 0 0 16px 0;
  color: #303133;
  font-size: 16px;
}

.role-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.role-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.role-name {
  font-weight: 500;
  color: #303133;
}

.role-desc {
  font-size: 12px;
  color: #909399;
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
</style> 