<template>
  <div class="layout-container">
    <!-- 侧边栏 -->
    <div class="sidebar" :class="{ 'sidebar-collapsed': isCollapsed }">
      <div class="logo-container">
        <div class="logo-wrapper">
          <el-icon class="logo-icon"><Lock /></el-icon>
          <h2 class="logo" v-show="!isCollapsed">Suricata</h2>
        </div>
        <el-button 
          class="collapse-btn" 
          text 
          @click="toggleSidebar"
          size="small"
        >
          <el-icon><Expand v-if="isCollapsed" /><Fold v-else /></el-icon>
        </el-button>
      </div>
      <el-menu
        :default-active="activeMenu"
        class="sidebar-menu"
        background-color="#2c3e50"
        text-color="#bdc3c7"
        active-text-color="#ffffff"
        :collapse="isCollapsed"
        router
      >
        <el-menu-item index="/dashboard">
          <el-icon><Odometer /></el-icon>
          <span>仪表盘</span>
        </el-menu-item>
        <el-menu-item index="/alerts">
          <el-icon><Warning /></el-icon>
          <span>告警管理</span>
        </el-menu-item>
        <el-menu-item index="/rules">
          <el-icon><Files /></el-icon>
          <span>规则管理</span>
        </el-menu-item>
        <el-menu-item index="/nodes">
          <el-icon><Monitor /></el-icon>
          <span>节点监控</span>
        </el-menu-item>
        <el-menu-item index="/whitelist">
          <el-icon><List /></el-icon>
          <span>白名单管理</span>
        </el-menu-item>
        <el-menu-item index="/analysis">
          <el-icon><DataAnalysis /></el-icon>
          <span>高级分析</span>
        </el-menu-item>
        <el-menu-item index="/system">
          <el-icon><Setting /></el-icon>
          <span>系统管理</span>
        </el-menu-item>
      </el-menu>
    </div>
    
    <!-- 主内容区 -->
    <div class="main-container">
      <!-- 顶部导航栏 -->
      <div class="navbar">
        <div class="navbar-left">
          <el-breadcrumb separator="/" class="breadcrumb">
            <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item>{{ currentRoute }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>
        <div class="navbar-right">
          <div class="navbar-actions">
            <el-tooltip content="刷新页面" placement="bottom">
              <el-button circle size="small" @click="refreshPage">
                <el-icon><RefreshRight /></el-icon>
              </el-button>
            </el-tooltip>
            <el-tooltip content="全屏" placement="bottom">
              <el-button circle size="small" @click="toggleFullscreen">
                <el-icon><FullScreen /></el-icon>
              </el-button>
            </el-tooltip>
            <el-dropdown class="user-dropdown">
              <div class="user-info">
                <el-avatar class="user-avatar" :size="32">
                  <el-icon><User /></el-icon>
                </el-avatar>
                <span class="username">管理员</span>
                <el-icon class="dropdown-icon"><ArrowDown /></el-icon>
              </div>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item @click="openProfile">
                    <el-icon><User /></el-icon>
                    个人信息
                  </el-dropdown-item>
                  <el-dropdown-item @click="openChangePwd">
                    <el-icon><Lock /></el-icon>
                    修改密码
                  </el-dropdown-item>
                  <el-dropdown-item divided @click="handleLogout">
                    <el-icon><SwitchButton /></el-icon>
                    退出登录
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </div>
      </div>
      
      <!-- 页面内容 -->
      <div class="content-container">
        <router-view />
        <ChangePasswordDialog v-model="showChangePwd" />
        <ProfileDialog v-model="showProfile" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  Lock,
  Expand,
  Fold,
  Odometer,
  Warning,
  Files,
  Monitor,
  List,
  DataAnalysis,
  Setting,
  RefreshRight,
  FullScreen,
  User,
  ArrowDown,
  SwitchButton
} from '@element-plus/icons-vue'
import Cookies from 'js-cookie'
import ChangePasswordDialog from '@/views/account/ChangePasswordDialog.vue'
import ProfileDialog from '@/views/account/ProfileDialog.vue'

const route = useRoute()
const router = useRouter()
const isCollapsed = ref(false)
const showChangePwd = ref(false)
const openChangePwd = () => { showChangePwd.value = true }
const showProfile = ref(false)
const openProfile = () => { showProfile.value = true }

// 当前激活的菜单项
const activeMenu = computed(() => {
  return route.path
})

// 当前路由名称
const currentRoute = computed(() => {
  return route.meta.title || ''
})

// 切换侧边栏
const toggleSidebar = () => {
  isCollapsed.value = !isCollapsed.value
}

// 刷新页面
const refreshPage = () => {
  location.reload()
}

// 切换全屏
const toggleFullscreen = () => {
  if (document.fullscreenElement) {
    document.exitFullscreen()
  } else {
    document.documentElement.requestFullscreen()
  }
}

// 退出登录
const handleLogout = () => {
  import('@/api/user').then(({ logout }) => {
    logout().then(() => {
      ElMessage.success('已登出')
    }).catch(error => {
      // 后端接口不可用时也允许前端完成登出
      ElMessage.warning(error?.message || '登出接口不可用，已在本地清理登录状态')
    }).finally(() => {
      Cookies.remove('token')
      router.push('/login')
    })
  })
}
</script>

<style scoped>
.layout-container {
  display: flex;
  height: 100vh;
  overflow: hidden;
}

.sidebar {
  width: 240px;
  height: 100%;
  background: linear-gradient(180deg, #34495e 0%, #2c3e50 100%);
  transition: width 0.3s ease;
  overflow: hidden;
  box-shadow: 2px 0 8px rgba(0, 0, 0, 0.1);
}

.sidebar-collapsed {
  width: 64px;
}

.logo-container {
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 16px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  background: rgba(0, 0, 0, 0.1);
}

.logo-wrapper {
  display: flex;
  align-items: center;
  gap: 12px;
}

.logo-icon {
  font-size: 24px;
  color: #3498db;
}

.logo {
  color: #ffffff;
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  letter-spacing: 1px;
}

.collapse-btn {
  color: #bdc3c7;
  padding: 4px;
}

.collapse-btn:hover {
  color: #ffffff;
  background: rgba(255, 255, 255, 0.1);
}

.sidebar-menu {
  border-right: none;
  background: transparent;
}

.sidebar-menu .el-menu-item {
  margin: 4px 8px;
  border-radius: 8px;
  transition: all 0.3s ease;
}

.sidebar-menu .el-menu-item:hover {
  background: rgba(52, 152, 219, 0.1);
  color: #ffffff;
}

.sidebar-menu .el-menu-item.is-active {
  background: linear-gradient(135deg, #3498db 0%, #2980b9 100%);
  color: #ffffff;
  box-shadow: 0 4px 12px rgba(52, 152, 219, 0.3);
}

.main-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.navbar {
  height: 64px;
  padding: 0 24px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #ffffff;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  border-bottom: 1px solid #e8eaec;
}

.breadcrumb {
  font-size: 14px;
}

.navbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.user-dropdown {
  cursor: pointer;
  margin-left: 16px;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-radius: 20px;
  transition: all 0.3s ease;
}

.user-info:hover {
  background: #f5f7fa;
}

.user-avatar {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.username {
  font-size: 14px;
  font-weight: 500;
  color: #2c3e50;
}

.dropdown-icon {
  font-size: 12px;
  color: #909399;
  transition: transform 0.3s ease;
}

.user-dropdown:hover .dropdown-icon {
  transform: rotate(180deg);
}

.content-container {
  flex: 1;
  overflow-y: auto;
  background: #f8f9fa;
  position: relative;
}

.content-container::-webkit-scrollbar {
  width: 6px;
}

.content-container::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.content-container::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.content-container::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}
</style>