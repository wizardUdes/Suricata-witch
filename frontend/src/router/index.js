import { createRouter, createWebHistory } from 'vue-router'
import Cookies from 'js-cookie'

// 路由配置
const routes = [
  {
    path: '/',
    redirect: '/dashboard'
  },
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: { title: '仪表盘', icon: 'Odometer' }
      },
      {
        path: 'alerts',
        name: 'Alerts',
        component: () => import('@/views/alerts/index.vue'),
        meta: { title: '告警管理', icon: 'Warning' }
      },
      {
        path: 'rules',
        name: 'Rules',
        component: () => import('@/views/rules/index.vue'),
        meta: { title: '规则管理', icon: 'Files' },
        children: [
          {
            path: 'daily',
            name: 'DailyRules',
            component: () => import('@/views/rules/daily.vue'),
            meta: { title: '每日新增规则', icon: 'Calendar' }
          },
          {
            path: 'categories',
            name: 'RuleCategories',
            component: () => import('@/views/rules/categories.vue'),
            meta: { title: '规则分类', icon: 'Tree' }
          }
        ]
      },
      {
        path: 'nodes',
        name: 'Nodes',
        component: () => import('@/views/nodes/index.vue'),
        meta: { title: '节点监控', icon: 'Monitor' }
      },
      {
        path: 'nodes/:id',
        name: 'NodeDetail',
        component: () => import('@/views/nodes/detail.vue'),
        meta: { title: '节点详情', activeMenu: '/nodes' },
        hidden: true
      },
      {
        path: 'whitelist',
        name: 'Whitelist',
        component: () => import('@/views/whitelist/index.vue'),
        meta: { title: '白名单管理', icon: 'List' }
      },
      {
        path: 'analysis',
        name: 'Analysis',
        component: () => import('@/views/analysis/index.vue'),
        meta: { title: '高级分析', icon: 'DataAnalysis' }
      },
      {
        path: 'system',
        name: 'System',
        component: () => import('@/views/system/index.vue'),
        meta: { title: '系统管理', icon: 'Setting' },
        children: [
          {
            path: 'users',
            name: 'AdminUsers',
            component: () => import('@/views/admin/users/index.vue'),
            meta: { title: '用户管理', icon: 'User' }
          },
          {
            path: 'roles',
            name: 'AdminRoles',
            component: () => import('@/views/admin/roles/index.vue'),
            meta: { title: '角色管理', icon: 'UserFilled' }
          },
          {
            path: 'permissions',
            name: 'AdminPermissions',
            component: () => import('@/views/admin/permissions/index.vue'),
            meta: { title: '权限管理', icon: 'Lock' }
          }
        ]
      }
    ]
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录' }
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/error/404.vue'),
    meta: { title: '404' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  // 设置页面标题
  document.title = to.meta.title ? `${to.meta.title} - Suricata后台管理系统` : 'Suricata后台管理系统'
  
  // 登录验证逻辑
  const token = Cookies.get('token')
  console.log('路由守卫 - 目标路径:', to.path, '当前token:', token ? '存在' : '不存在')
  
  if (to.path === '/login') {
    // 如果已经有token，重定向到仪表板
    if (token) {
      console.log('已有token，重定向到仪表板')
      next('/dashboard')
    } else {
      console.log('无token，允许访问登录页')
      next()
    }
  } else {
    // 访问其他页面，检查是否有token
    if (!token) {
      console.log('无token，重定向到登录页')
      next('/login')
    } else {
      console.log('有token，允许访问')
      next()
    }
  }
})

export default router