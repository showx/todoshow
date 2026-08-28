import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '../stores/user'

const routes = [
  { path: '/login', component: () => import('../views/Login.vue'), meta: { public: true } },
  { path: '/register', component: () => import('../views/Register.vue'), meta: { public: true } },
  { path: '/', redirect: '/projects' },
  { path: '/projects', component: () => import('../views/Projects.vue') },
  {
    path: '/p/:projectId',
    component: () => import('../layouts/WorkspaceLayout.vue'),
    children: [
      { path: '', name: 'dashboard', component: () => import('../views/Dashboard.vue') },
      { path: 'stories', name: 'stories', component: () => import('../views/WorkItems.vue'), meta: { type: 'story' } },
      { path: 'tasks', name: 'tasks', component: () => import('../views/WorkItems.vue'), meta: { type: 'task' } },
      { path: 'bugs', name: 'bugs', component: () => import('../views/WorkItems.vue'), meta: { type: 'bug' } },
      { path: 'kanban', name: 'kanban', component: () => import('../views/Kanban.vue') },
      { path: 'iterations', name: 'iterations', component: () => import('../views/Iterations.vue') },
      { path: 'members', name: 'members', component: () => import('../views/Members.vue') },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  const user = useUserStore()
  if (to.meta.public) {
    if (user.isLogin && (to.path === '/login' || to.path === '/register')) {
      return '/projects'
    }
    return true
  }
  if (!user.isLogin) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (!user.profile) {
    try {
      await user.fetchMe()
    } catch {
      user.logout()
      return { path: '/login' }
    }
  }
  return true
})

export default router
