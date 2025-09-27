<template>
  <el-dialog
    v-model="dialogVisible"
    :title="isEdit ? '编辑权限' : '创建权限'"
    width="600px"
    :close-on-click-modal="false"
    @close="handleClose"
  >
    <el-form
      ref="formRef"
      :model="form"
      :rules="rules"
      label-width="100px"
      @submit.prevent
    >
      <el-form-item label="权限名称" prop="name">
        <el-input
          v-model="form.name"
          placeholder="请输入权限名称"
          :disabled="isEdit"
          maxlength="100"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="显示名称" prop="display_name">
        <el-input
          v-model="form.display_name"
          placeholder="请输入显示名称"
          maxlength="100"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="描述" prop="description">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          placeholder="请输入权限描述"
          maxlength="255"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="资源" prop="resource">
        <el-input
          v-model="form.resource"
          placeholder="请输入资源名称（如：user, role, permission）"
          maxlength="100"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="操作" prop="action">
        <el-input
          v-model="form.action"
          placeholder="请输入操作名称（如：create, read, update, delete）"
          maxlength="50"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="权限类型" prop="type">
        <el-select v-model="form.type" placeholder="请选择权限类型" style="width: 100%">
          <el-option label="菜单" :value="1" />
          <el-option label="API" :value="2" />
          <el-option label="按钮" :value="3" />
        </el-select>
      </el-form-item>

      <el-form-item label="状态" prop="status">
        <el-select v-model="form.status" placeholder="请选择状态" style="width: 100%">
          <el-option label="启用" :value="1" />
          <el-option label="停用" :value="2" />
        </el-select>
      </el-form-item>
    </el-form>

    <template #footer>
      <div class="dialog-footer">
        <el-button @click="handleClose">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="loading">
          {{ isEdit ? '更新' : '创建' }}
        </el-button>
      </div>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, reactive, computed, watch, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { createPermission, updatePermission } from '@/api/admin'

// Props
const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false
  },
  permission: {
    type: Object,
    default: null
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
  name: '',
  display_name: '',
  description: '',
  resource: '',
  action: '',
  type: 2,
  status: 1
})

// 表单验证规则
const rules = reactive({
  name: [
    { required: true, message: '请输入权限名称', trigger: 'blur' },
    { min: 2, max: 100, message: '权限名称长度在 2 到 100 个字符', trigger: 'blur' }
  ],
  display_name: [
    { max: 100, message: '显示名称长度不能超过 100 个字符', trigger: 'blur' }
  ],
  description: [
    { max: 255, message: '描述长度不能超过 255 个字符', trigger: 'blur' }
  ],
  resource: [
    { required: true, message: '请输入资源名称', trigger: 'blur' },
    { min: 2, max: 100, message: '资源名称长度在 2 到 100 个字符', trigger: 'blur' }
  ],
  action: [
    { required: true, message: '请输入操作名称', trigger: 'blur' },
    { min: 2, max: 50, message: '操作名称长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  type: [
    { required: true, message: '请选择权限类型', trigger: 'change' }
  ],
  status: [
    { required: true, message: '请选择状态', trigger: 'change' }
  ]
})

// 计算属性
const isEdit = computed(() => !!props.permission)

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
  if (props.permission) {
    // 编辑模式
    Object.assign(form, {
      name: props.permission.name || '',
      display_name: props.permission.display_name || '',
      description: props.permission.description || '',
      resource: props.permission.resource || '',
      action: props.permission.action || '',
      type: props.permission.type || 2,
      status: props.permission.status || 1
    })
  } else {
    // 创建模式
    Object.assign(form, {
      name: '',
      display_name: '',
      description: '',
      resource: '',
      action: '',
      type: 2,
      status: 1
    })
  }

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
    
    loading.value = true
    
    const submitData = {
      name: form.name,
      display_name: form.display_name,
      description: form.description,
      resource: form.resource,
      action: form.action,
      type: form.type,
      status: form.status
    }

    if (!isEdit.value) {
      // 创建权限
      await createPermission(submitData)
      ElMessage.success('权限创建成功')
    } else {
      // 更新权限
      await updatePermission(props.permission.id, submitData)
      ElMessage.success('权限更新成功')
    }

    emit('success')
  } catch (error) {
    if (error !== 'cancel') {
      console.error('提交失败:', error)
      ElMessage.error('操作失败，请重试')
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

:deep(.el-textarea__inner) {
  border-radius: 6px;
}
</style> 