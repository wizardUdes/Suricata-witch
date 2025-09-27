<template>
  <el-dialog
    v-model="dialogVisible"
    title="批量更新用户"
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
        <p>将更新选中的 {{ users.length }} 个用户</p>
        <p>用户列表：{{ userNames.join(', ') }}</p>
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
          <el-option label="未激活" :value="1" />
          <el-option label="激活" :value="2" />
          <el-option label="锁定" :value="3" />
        </el-select>
      </el-form-item>

      <el-form-item label="角色" prop="role_ids">
        <el-select
          v-model="form.role_ids"
          multiple
          placeholder="请选择角色"
          style="width: 100%"
          clearable
        >
          <el-option
            v-for="role in roles"
            :key="role.id"
            :label="role.display_name || role.name"
            :value="role.id"
          />
        </el-select>
        <div class="form-tip">
          <small>留空表示不修改角色，选择角色将替换现有角色</small>
        </div>
      </el-form-item>

      <el-form-item label="操作类型" prop="operation_type">
        <el-radio-group v-model="form.operation_type">
          <el-radio label="replace">替换</el-radio>
          <el-radio label="add">添加</el-radio>
          <el-radio label="remove">移除</el-radio>
        </el-radio-group>
        <div class="form-tip">
          <small>
            替换：完全替换现有角色<br>
            添加：在现有角色基础上添加新角色<br>
            移除：从现有角色中移除选中的角色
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
import { batchUpdateUsers } from '@/api/admin'

// Props
const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false
  },
  users: {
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
  role_ids: [],
  operation_type: 'replace'
})

// 表单验证规则
const rules = reactive({
  operation_type: [
    { required: true, message: '请选择操作类型', trigger: 'change' }
  ]
})

// 计算属性
const userNames = computed(() => {
  return props.users.map(user => user.username)
})

const roles = computed(() => {
  // 这里应该从父组件传入角色列表，暂时返回空数组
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
    role_ids: [],
    operation_type: 'replace'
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
    if (!form.status && form.role_ids.length === 0) {
      ElMessage.warning('请至少选择一个要更新的字段')
      return
    }
    
    loading.value = true
    
    const updateData = {
      user_ids: props.users.map(user => user.id),
      updates: {}
    }

    if (form.status !== null) {
      updateData.updates.status = form.status
    }

    if (form.role_ids.length > 0) {
      updateData.updates.role_ids = form.role_ids
      updateData.updates.role_operation = form.operation_type
    }

    await batchUpdateUsers(updateData)
    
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