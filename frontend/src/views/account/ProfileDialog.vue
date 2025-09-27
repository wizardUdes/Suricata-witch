<template>
  <el-dialog v-model="model" title="个人信息" width="520px">
    <el-descriptions :column="1" border>
      <el-descriptions-item label="用户名">{{ info.username }}</el-descriptions-item>
      <el-descriptions-item label="姓名">{{ info.real_name }}</el-descriptions-item>
      <el-descriptions-item label="邮箱">{{ info.email }}</el-descriptions-item>
      <el-descriptions-item label="电话">{{ info.phone }}</el-descriptions-item>
      <el-descriptions-item label="角色">
        <el-tag v-for="r in info.roles" :key="r.id" style="margin-right:6px">{{ r.name }}</el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="创建时间">{{ info.created_at }}</el-descriptions-item>
    </el-descriptions>
  </el-dialog>
  
</template>

<script setup>
import { ref, watch } from 'vue'
import { getUserInfo } from '@/api/user'

const props = defineProps({ modelValue: { type: Boolean, default: false } })
const emit = defineEmits(['update:modelValue'])

const model = ref(false)
const info = ref({ roles: [] })

watch(() => props.modelValue, async v => {
  model.value = v
  if (v) {
    const res = await getUserInfo()
    info.value = res.data || res // 兼容不同响应包裹
  }
})
watch(model, v => emit('update:modelValue', v))
</script>

