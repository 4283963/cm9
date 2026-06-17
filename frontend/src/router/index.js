import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    name: 'Dashboard',
    component: () => import('../views/Dashboard.vue')
  },
  {
    path: '/branches',
    name: 'BranchReport',
    component: () => import('../views/BranchReport.vue')
  },
  {
    path: '/allocations',
    name: 'AllocationManage',
    component: () => import('../views/AllocationManage.vue')
  },
  {
    path: '/vault',
    name: 'VaultMonitor',
    component: () => import('../views/VaultMonitor.vue')
  },
  {
    path: '/alerts',
    name: 'AlertCenter',
    component: () => import('../views/AlertCenter.vue')
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router
