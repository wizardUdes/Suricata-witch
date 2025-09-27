<template>
  <div class="system-management">
    <!-- 页面标题 -->
    <div class="page-header">
      <h2>系统管理</h2>
      <p>管理系统配置、用户权限和系统设置</p>
    </div>

    <!-- 功能卡片 -->
    <div class="feature-cards">
      <el-row :gutter="20">
        <el-col :span="8">
          <el-card class="feature-card" @click="navigateToUsers">
            <div class="card-content">
              <div class="card-icon">
                <el-icon size="48" color="#409EFF">
                  <User />
                </el-icon>
              </div>
              <div class="card-info">
                <h3>用户管理</h3>
                <p>管理系统用户账号、角色分配和权限控制</p>
              </div>
            </div>
          </el-card>
        </el-col>

        <el-col :span="8">
          <el-card class="feature-card" @click="navigateToRoles">
            <div class="card-content">
              <div class="card-icon">
                <el-icon size="48" color="#67C23A">
                  <UserFilled />
                </el-icon>
              </div>
              <div class="card-info">
                <h3>角色管理</h3>
                <p>管理系统角色定义、权限分配和用户关联</p>
              </div>
            </div>
          </el-card>
        </el-col>

        <el-col :span="8">
          <el-card class="feature-card" @click="navigateToPermissions">
            <div class="card-content">
              <div class="card-icon">
                <el-icon size="48" color="#E6A23C">
                  <Lock />
                </el-icon>
              </div>
              <div class="card-info">
                <h3>权限管理</h3>
                <p>管理系统权限定义、资源控制和访问规则</p>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>

    <!-- 系统信息 -->
    <div class="system-info">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>系统信息</span>
          </div>
        </template>
        
        <el-descriptions :column="2" border>
          <el-descriptions-item label="系统名称">NetWatch 网络安全监控系统</el-descriptions-item>
          <el-descriptions-item label="系统版本">v1.0.0</el-descriptions-item>
          <el-descriptions-item label="运行环境">Vue 3 + Element Plus</el-descriptions-item>
          <el-descriptions-item label="后端服务">Go + Gin + GORM</el-descriptions-item>
          <el-descriptions-item label="数据库">MySQL + Redis</el-descriptions-item>
          <el-descriptions-item label="权限模型">RBAC</el-descriptions-item>
        </el-descriptions>
      </el-card>
    </div>

    <!-- 快速操作 -->
    <div class="quick-actions">
      <el-card>
        <template #header>
          <div class="card-header">
            <span>快速操作</span>
          </div>
        </template>
        
        <div class="action-buttons">
          <el-button type="primary" @click="navigateToUsers">
            <el-icon><User /></el-icon>
            创建用户
          </el-button>
          <el-button type="success" @click="navigateToRoles">
            <el-icon><UserFilled /></el-icon>
            创建角色
          </el-button>
          <el-button type="warning" @click="navigateToPermissions">
            <el-icon><Lock /></el-icon>
            创建权限
          </el-button>
          <el-button @click="refreshSystem">
            <el-icon><Refresh /></el-icon>
            刷新系统
          </el-button>
        </div>
      </el-card>
    </div>

    <!-- 子路由内容 -->
    <router-view />
  </div>
</template>

<script setup>
import { ElMessage } from 'element-plus'
import { User, UserFilled, Lock, Refresh } from '@element-plus/icons-vue'
import { useRouter } from 'vue-router'

const router = useRouter()

// 导航到用户管理
const navigateToUsers = () => {
  console.log('navigateToUsers 被调用')
  console.log('当前路由:', router.currentRoute.value.path)
  router.push('/system/users')
}

// 导航到角色管理
const navigateToRoles = () => {
  console.log('navigateToRoles 被调用')
  console.log('当前路由:', router.currentRoute.value.path)
  router.push('/system/roles')
}

// 导航到权限管理
const navigateToPermissions = () => {
  console.log('navigateToPermissions 被调用')
  console.log('当前路由:', router.currentRoute.value.path)
  router.push('/system/permissions')
}

// 刷新系统
const refreshSystem = () => {
  ElMessage.success('系统刷新成功')
  // 这里可以添加实际的系统刷新逻辑
}
</script>

<style scoped>
.system-management {
  padding: 20px;
}

.page-header {
  margin-bottom: 30px;
  text-align: center;
}

.page-header h2 {
  margin: 0 0 12px 0;
  font-size: 28px;
  font-weight: 600;
  color: #303133;
}

.page-header p {
  margin: 0;
  color: #909399;
  font-size: 16px;
}

.feature-cards {
  margin-bottom: 30px;
}

.feature-card {
  cursor: pointer;
  transition: all 0.3s ease;
  height: 200px;
  display: flex;
  align-items: center;
}

.feature-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 8px 25px rgba(0, 0, 0, 0.15);
}

.card-content {
  display: flex;
  align-items: center;
  width: 100%;
}

.card-icon {
  margin-right: 20px;
  flex-shrink: 0;
}

.card-info h3 {
  margin: 0 0 12px 0;
  font-size: 20px;
  font-weight: 600;
  color: #303133;
}

.card-info p {
  margin: 0;
  color: #606266;
  line-height: 1.6;
  font-size: 14px;
}

.system-info {
  margin-bottom: 30px;
}

.quick-actions {
  margin-bottom: 30px;
}

.card-header {
  font-weight: 600;
  font-size: 16px;
  color: #303133;
}

.action-buttons {
  display: flex;
  gap: 15px;
  flex-wrap: wrap;
}

.action-buttons .el-button {
  min-width: 120px;
}

:deep(.el-card) {
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

:deep(.el-descriptions) {
  margin-top: 10px;
}

:deep(.el-descriptions__label) {
  font-weight: 500;
  color: #606266;
}

:deep(.el-descriptions__content) {
  color: #303133;
}
</style>