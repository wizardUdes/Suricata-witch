<template>
  <div class="page-container">
    <!-- 页面标题区域 -->
    <div class="page-header">
      <div class="header-content">
        <h1 class="page-title">
          <el-icon class="title-icon"><List /></el-icon>
          白名单管理
        </h1>
        <p class="page-subtitle">统一管理各类白名单，减少误报</p>
      </div>
    </div>

    <!-- 统一白名单管理 -->
    <div class="card-container">
      <unified-whitelist />
    </div>
  </div>
</template>

<script setup>
import { List } from '@element-plus/icons-vue'
import UnifiedWhitelist from './unified.vue'
</script>

<style scoped>
.page-container {
  padding: 20px;
}

.page-header {
  margin-bottom: 20px;
}

.header-content {
  display: flex;
  flex-direction: column;
}

.page-title {
  font-size: 24px;
  font-weight: 600;
  color: #303133;
  margin: 0 0 8px 0;
  display: flex;
  align-items: center;
}

.title-icon {
  margin-right: 8px;
  color: #409eff;
}

.page-subtitle {
  font-size: 14px;
  color: #909399;
  margin: 0;
}

.card-container {
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  padding: 20px;
}
</style>