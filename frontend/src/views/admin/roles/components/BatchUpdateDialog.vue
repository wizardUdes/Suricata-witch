<template>
  <el-dialog
    v-model="dialogVisible"
    title="批量更新角色"
    width="600px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <div class="batch-info">
      <el-alert
        title="批量更新说明"
        type="info"
        :closable="false"
        show-icon
      >
        <p>将更新选中的 {{ roles.length }} 个角色</p>
        <p>角色列表：{{ roleNames.join(', ') }}</p>
      </el-alert>
    </div>

    <el-divider />

    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
      @submit.prevent
    >
      <el-form-item label="状态" prop="status">
        <el-select v-model="form.status" placeholder="请选择状态" clearable style="width: 100%">
          <el-option label="启用" :value="1" />
          <el-option label="停用" :value="2" />
        </el-select>
      </el-form-item>

      <el-form-item label="权限操作" prop="permission_operation">
        <el-radio-group v-model="form.permission_operation">
          <el-radio label="none">不修改权限</el-radio>
          <el-radio label="add">添加权限</el-radio>
          <el-radio label="remove">移除权限</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item 
        label="权限" 
        prop="permission_ids" 
        v-if="form.permission_operation !== 'none'"
      >
        <el-select
          v-model="form.permission_ids"
          multiple
          placeholder="请选择权限"
          style="width: 100%"
          filterable
        >
          <el-option
            v-for="permission in availablePermissions"
            :key="permission.id"
            :label="`${permission.display_name || permission.name} (${permission.resource}:${permission.action})`"
            :value="permission.id"
          />
        </el-select>
        <div class="form-tip">
          <small>
            <span v-if="form.permission_operation === 'add'">将在现有权限基础上添加选中的权限</span>
            <span v-if="form.permission_operation === 'remove'">将从现有权限中移除选中的权限</span>
          </small>
        </div>
      </el-form-item>
    </el-form>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="loading">
          确定更新
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, reactive, computed, watch, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { batchUpdateRoles } from '@/api/admin'

// Props
const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false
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
const formRef = ref(null)

// 表单数据
const form = reactive({
  status: null,
  permission_operation: 'none',
  permission_ids: []
})

// 表单验证规则
const rules = reactive({
  permission_operation: [
    { required: true, message: '请选择权限操作', trigger: 'change' }
  ]
})

// 计算属性
const roleNames = computed(() => {
  return props.roles.map(role => role.display_name || role.name)
})

const availablePermissions = computed(() => {
  // 这里应该从父组件传入权限列表，暂时返回空数组
  return []
})

// 监听器
watch(
  () => props.modelValue,
  (val) => {
    dialogVisible.value = val
    if (val) {
      nextTick(() => {
        initForm()
      })
    }
  }
)

watch(dialogVisible, (val) => {
  emit('update:modelValue', val)
})

// 初始化表单
const initForm = () => {
  Object.assign(form, {
    status: null,
    permission_operation: 'none',
    permission_ids: []
  })

  // 重置表单验证
  if (formRef.value) {
    formRef.value.clearValidate()
  }
}

// 提交表单
const handleSubmit = async () => {
  try {
    // 表单验证
    await formRef.value.validate()
    
    // 检查是否有更新内容
    if (!form.status && form.permission_operation === 'none') {
      ElMessage.warning('请至少选择一个要更新的字段')
      return
    }
    
    loading.value = true
    
    const updateData = {
      role_ids: props.roles.map(role => role.id),
      updates: {}
    }

    if (form.status !== null) {
      updateData.updates.status = form.status
    }

    if (form.permission_operation !== 'none') {
      updateData.updates.permission_ids = form.permission_ids
      updateData.updates.permission_operation = form.permission_operation
    }

    await batchUpdateRoles(updateData)
    
    ElMessage.success('批量更新成功')
    emit('success')
  } catch (error) {
    if (error !== 'cancel') {
      console.error('批量更新失败:', error)
      ElMessage.error('批量更新失败，请重试')
    }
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
.batch-info {
  margin-bottom: 20px;
}

.batch-info p {
  margin: 8px 0;
}

.form-tip {
  margin-top: 8px;
  color: #909399;
  line-height: 1.4;
}

.dialog-footer {
  text-align: right;
}

:deep(.el-form-item__label) {
  font-weight: 500;
}

:deep(.el-select) {
  width: 100%;
}

:deep(.el-radio-group) {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
</style> 