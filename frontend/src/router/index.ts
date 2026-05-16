import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { pinia } from '@/stores/pinia'

const APP_NAME = '无线电数据查询服务平台'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/LoginView.vue'),
    meta: { public: true, title: '登录' },
  },
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'dashboard',
        component: () => import('@/views/DashboardView.vue'),
        meta: { title: '仪表盘' },
      },
      {
        path: 'frequency',
        name: 'frequency',
        component: () => import('@/views/FrequencySearchView.vue'),
        meta: { title: '频率检索' },
      },
      {
        path: 'footnotes',
        name: 'footnotes',
        component: () => import('@/views/FootnoteSearchView.vue'),
        meta: { title: '脚注检索' },
      },
      {
        path: 'documents',
        name: 'documents',
        component: () => import('@/views/DocumentSearchView.vue'),
        meta: { title: '文档检索' },
      },
      {
        path: 'smart',
        name: 'smart',
        component: () => import('@/views/SmartSearchView.vue'),
        meta: { title: '智能检索' },
      },
      {
        path: 'reports',
        name: 'reports',
        component: () => import('@/views/ReportView.vue'),
        meta: { title: '报告生成' },
      },
      {
        path: 'admin',
        name: 'admin',
        component: () => import('@/views/admin/AdminDashboardView.vue'),
        meta: { title: '管理后台' },
      },
      {
        path: 'admin/users',
        name: 'admin-users',
        component: () => import('@/views/admin/AdminUsersView.vue'),
        meta: { title: '用户管理', permission: 'user:view' },
      },
      {
        path: 'admin/groups',
        name: 'admin-groups',
        component: () => import('@/views/admin/AdminGroupsView.vue'),
        meta: { title: '权限组', permission: 'group:view' },
      },
      {
        path: 'admin/documents',
        name: 'admin-documents',
        component: () => import('@/views/admin/AdminDocumentsView.vue'),
        meta: { title: '文档管理', permission: 'document:view' },
      },
      {
        path: 'admin/audit-logs',
        name: 'admin-audit-logs',
        component: () => import('@/views/admin/AdminAuditLogsView.vue'),
        meta: { title: '审计日志', permission: 'audit:view' },
      },
      {
        path: 'profile',
        name: 'profile',
        component: () => import('@/views/ProfileView.vue'),
        meta: { title: '个人用户管理' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFoundView.vue'),
    meta: { public: true, title: '页面不存在' },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  const authStore = useAuthStore(pinia)
  authStore.hydrate()

  if (authStore.token && !authStore.user) {
    await authStore.refreshCurrentUser()
  }

  const isPublic = Boolean(to.meta.public)

  if (!isPublic && !authStore.isAuthenticated) {
    return {
      name: 'login',
      query: {
        redirect: to.fullPath,
      },
    }
  }

  const requiredPermission = typeof to.meta.permission === 'string' ? to.meta.permission : ''
  if (requiredPermission && !authStore.can(requiredPermission)) {
    return { name: 'dashboard' }
  }
  if (to.name === 'login' && authStore.isAuthenticated) {
    return { name: 'dashboard' }
  }

  return true
})

router.afterEach((to) => {
  const pageTitle = typeof to.meta.title === 'string' ? to.meta.title : APP_NAME
  document.title = `${pageTitle} | ${APP_NAME}`
})

export default router




