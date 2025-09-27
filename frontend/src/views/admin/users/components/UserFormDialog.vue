<template>
  <el-dialog
    v-model="dialogVisible"
    :title="isEdit ? '编辑用户' : '创建用户'"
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
      <el-form-item label="用户名" prop="username">
        <el-input
          v-model="form.username"
          placeholder="请输入用户名"
          :disabled="isEdit"
          maxlength="50"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="邮箱" prop="email">
        <el-input
          v-model="form.email"
          placeholder="请输入邮箱"
          maxlength="100"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="密码" prop="password" v-if="!isEdit">
        <el-input
          v-model="form.password"
          type="password"
          placeholder="请输入密码"
          maxlength="50"
          show-word-limit
          show-password
        />
      </el-form-item>

      <el-form-item label="确认密码" prop="confirmPassword" v-if="!isEdit">
        <el-input
          v-model="form.confirmPassword"
          type="password"
          placeholder="请再次输入密码"
          maxlength="50"
          show-word-limit
          show-password
        />
      </el-form-item>

      <el-form-item label="真实姓名" prop="real_name">
        <el-input
          v-model="form.real_name"
          placeholder="请输入真实姓名"
          maxlength="100"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="电话" prop="phone">
        <el-input
          v-model="form.phone"
          placeholder="请输入电话号码"
          maxlength="20"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="头像" prop="avatar">
        <el-input
          v-model="form.avatar"
          placeholder="请输入头像URL"
          maxlength="255"
          show-word-limit
        />
      </el-form-item>

      <el-form-item label="状态" prop="status">
        <el-select v-model="form.status" placeholder="请选择状态" style="width: 100%">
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
        >
          <el-option
            v-for="role in roles"
            :key="role.id"
            :label="role.display_name || role.name"
            :value="role.id"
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
import { createUser, updateUser } from '@/api/admin'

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
const formRef = ref(null)

// 表单数据
const form = reactive({
  username: '',
  email: '',
  password: '',
  confirmPassword: '',
  real_name: '',
  phone: '',
  avatar: '',
  status: 2,
  role_ids: []
})

// 表单验证规则
const rules = reactive({
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 50, message: '用户名长度在 3 到 50 个字符', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 50, message: '密码长度在 6 到 50 个字符', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入密码', trigger: 'blur' },
    {
      validator: (rule, value, callback) => {
        if (value !== form.password) {
          callback(new Error('两次输入密码不一致'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  real_name: [
    { max: 100, message: '真实姓名长度不能超过 100 个字符', trigger: 'blur' }
  ],
  phone: [
    { max: 20, message: '电话号码长度不能超过 20 个字符', trigger: 'blur' }
  ],
  avatar: [
    { max: 255, message: '头像URL长度不能超过 255 个字符', trigger: 'blur' }
  ],
  status: [
    { required: true, message: '请选择状态', trigger: 'change' }
  ]
})

// 计算属性
const isEdit = computed(() => !!props.user)

// 监听器
watch(
  () => props.modelValue,
  (val) => {
    console.log('UserFormDialog: props.modelValue changed to:', val)
    dialogVisible.value = val
    if (val) {
      nextTick(() => {
        console.log('UserFormDialog: initializing form')
        initForm()
      })
    }
  }
)

watch(dialogVisible, (val) => {
  console.log('UserFormDialog: dialogVisible changed to:', val)
  emit('update:modelValue', val)
})

// 初始化表单
const initForm = () => {
  if (props.user) {
    // 编辑模式
    Object.assign(form, {
      username: props.user.username || '',
      email: props.user.email || '',
      password: '',
      confirmPassword: '',
      real_name: props.user.real_name || '',
      phone: props.user.phone || '',
      avatar: props.user.avatar || '',
      status: props.user.status || 2,
      role_ids: props.user.roles ? props.user.roles.map(role => role.id) : []
    })
  } else {
    // 创建模式
    Object.assign(form, {
      username: '',
      email: '',
      password: '',
      confirmPassword: '',
      real_name: '',
      phone: '',
      avatar: '',
      status: 2,
      role_ids: []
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
      username: form.username,
      email: form.email,
      real_name: form.real_name,
      phone: form.phone,
      avatar: form.avatar,
      status: form.status,
      role_ids: form.role_ids
    }

    if (!isEdit.value) {
      // 创建用户
      submitData.password = form.password
      await createUser(submitData)
      ElMessage.success('用户创建成功')
    } else {
      // 更新用户
      await updateUser(props.user.id, submitData)
      ElMessage.success('用户更新成功')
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
</style> 