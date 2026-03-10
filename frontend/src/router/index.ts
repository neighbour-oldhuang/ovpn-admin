import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/Login.vue')
    },
    {
      path: '/',
      component: () => import('@/views/Layout.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: '',
          redirect: '/servers'
        },
        {
          path: '/servers',
          name: 'Servers',
          component: () => import('@/views/Servers.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: '/servers-k8s',
          name: 'ServersK8s',
          component: () => import('@/views/ServersK8s.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: '/k8s-servers/:id',
          name: 'K8sServerDetail',
          component: () => import('@/views/K8sServerDetail.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: '/servers/:id/clients',
          name: 'Clients',
          component: () => import('@/views/Clients.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: '/clients',
          name: 'ClientsQuery',
          component: () => import('@/views/Clients.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: '/logs',
          name: 'Logs',
          component: () => import('@/views/Logs.vue'),
          meta: { requiresAuth: true }
        },
        {
          path: '/settings',
          name: 'Settings',
          component: () => import('@/views/Settings.vue'),
          meta: { requiresAuth: true }
        }
      ]
    }
  ]
})

router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()
  
  if (to.meta.requiresAuth && !authStore.isAuthenticated()) {
    next('/login')
  } else if (to.path === '/login' && authStore.isAuthenticated()) {
    next('/')
  } else {
    next()
  }
})

export default router
