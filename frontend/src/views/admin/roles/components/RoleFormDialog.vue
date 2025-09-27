<template>
  <el-dialog
    v-model="dialogVisible"
    :title="isEdit ? '编辑角色' : '创建角色'"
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
      <el-form-item label="角色名称" prop="name">
        <el-input
          v-model="form.name"
          placeholder="请输入角色名称"
          :disabled="isEdit"
          maxlength="50"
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
          placeholder="请输入角色描述"
          maxlength="255"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="状态" prop="status">
        <el-select v-model="form.status" placeholder="请选择状态" style="width: 100%">
          <el-option label="启用" :value="1" />
          <el-option label="停用" :value="2" />
        </el-select>
      </el-form-item>

      <el-form-item label="权限" prop="permission_ids">
        <el-select
          v-model="form.permission_ids"
          multiple
          placeholder="请选择权限"
          style="width: 100%"
          filterable
        >
          <el-option
            v-for="permission in permissions"
            :key="permission.id"
            :label="`${permission.display_name || permission.name} (${permission.resource}:${permission.action})`"
            :value="permission.id"
          />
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
import { createRole, updateRole } from '@/api/admin'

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
const formRef = ref(null)

// 表单数据
const form = reactive({
  name: '',
  display_name: '',
  description: '',
  status: 1,
  permission_ids: []
})

// 表单验证规则
const rules = reactive({
  name: [
    { required: true, message: '请输入角色名称', trigger: 'blur' },
    { min: 2, max: 50, message: '角色名称长度在 2 到 50 个字符', trigger: 'blur' }
  ],
  display_name: [
    { max: 100, message: '显示名称长度不能超过 100 个字符', trigger: 'blur' }
  ],
  description: [
    { max: 255, message: '描述长度不能超过 255 个字符', trigger: 'blur' }
  ],
  status: [
    { required: true, message: '请选择状态', trigger: 'change' }
  ]
})

// 计算属性
const isEdit = computed(() => !!props.role)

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
  if (props.role) {
    // 编辑模式
    Object.assign(form, {
      name: props.role.name || '',
      display_name: props.role.display_name || '',
      description: props.role.description || '',
      status: props.role.status || 1,
      permission_ids: props.role.permissions ? props.role.permissions.map(p => p.id) : []
    })
  } else {
    // 创建模式
    Object.assign(form, {
      name: '',
      display_name: '',
      description: '',
      status: 1,
      permission_ids: []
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
      status: form.status,
      permission_ids: form.permission_ids
    }

    if (!isEdit.value) {
      // 创建角色
      await createRole(submitData)
      ElMessage.success('角色创建成功')
    } else {
      // 更新角色
      await updateRole(props.role.id, submitData)
      ElMessage.success('角色更新成功')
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