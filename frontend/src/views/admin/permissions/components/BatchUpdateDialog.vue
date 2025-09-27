<template>
  <el-dialog
    v-model="dialogVisible"
    title="批量更新权限"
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
        <p>将更新选中的 {{ permissions.length }} 个权限</p>
        <p>权限列表：{{ permissionNames.join(', ') }}</p>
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
      <el-form-item label="权限类型" prop="type">
        <el-select v-model="form.type" placeholder="请选择类型" clearable style="width: 100%">
          <el-option label="菜单" :value="1" />
          <el-option label="API" :value="2" />
          <el-option label="按钮" :value="3" />
        </el-select>
      </el-form-item>

      <el-form-item label="状态" prop="status">
        <el-select v-model="form.status" placeholder="请选择状态" clearable style="width: 100%">
          <el-option label="启用" :value="1" />
          <el-option label="停用" :value="2" />
        </el-select>
      </el-form-item>

      <el-form-item label="资源前缀" prop="resource_prefix">
        <el-input
          v-model="form.resource_prefix"
          placeholder="请输入资源前缀（如：admin, system）"
          maxlength="50"
          show-word-limit
        />
        <div class="form-tip">
          <small>留空表示不修改资源前缀，输入前缀将替换现有资源的前缀部分</small>
        </div>
      </el-form-item>

      <el-form-item label="操作前缀" prop="action_prefix">
        <el-input
          v-model="form.action_prefix"
          placeholder="请输入操作前缀（如：manage, view）"
          maxlength="30"
          show-word-limit
        />
        <div class="form-tip">
          <small>留空表示不修改操作前缀，输入前缀将替换现有操作的前缀部分</small>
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
import { batchUpdatePermissions } from '@/api/admin'

// Props
const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false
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
const formRef = ref(null)

// 表单数据
const form = reactive({
  type: null,
  status: null,
  resource_prefix: '',
  action_prefix: ''
})

// 表单验证规则
const rules = reactive({
  // 可以添加验证规则
})

// 计算属性
const permissionNames = computed(() => {
  return props.permissions.map(p => p.display_name || p.name)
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
    type: null,
    status: null,
    resource_prefix: '',
    action_prefix: ''
  })

  // 重置表单验证
  if (formRef.value) {
    formRef.value.clearValidate()
  }
}

// 提交表单
const handleSubmit = async () => {
  try {
    // 检查是否有更新内容
    if (!form.type && !form.status && !form.resource_prefix && !form.action_prefix) {
      ElMessage.warning('请至少选择一个要更新的字段')
      return
    }
    
    loading.value = true
    
    const updateData = {
      permission_ids: props.permissions.map(p => p.id),
      updates: {}
    }

    if (form.type !== null) {
      updateData.updates.type = form.type
    }

    if (form.status !== null) {
      updateData.updates.status = form.status
    }

    if (form.resource_prefix) {
      updateData.updates.resource_prefix = form.resource_prefix
    }

    if (form.action_prefix) {
      updateData.updates.action_prefix = form.action_prefix
    }

    await batchUpdatePermissions(updateData)
    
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

:deep(.el-input__wrapper) {
  border-radius: 6px;
}

:deep(.el-select) {
  width: 100%;
}
</style> 