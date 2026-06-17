<template>
  <div class="app-container dark">
    <el-container>
      <el-aside width="220px" class="app-aside">
        <div class="logo-section">
          <el-icon :size="28" color="#d4a843"><HomeFilled /></el-icon>
          <span class="logo-text">金库管理系统</span>
        </div>
        <el-menu
          :default-active="currentRoute"
          class="app-menu"
          background-color="#1a2332"
          text-color="#b0bec5"
          active-text-color="#d4a843"
          router
        >
          <el-menu-item index="/">
            <el-icon><Monitor /></el-icon>
            <span>可视化看板</span>
          </el-menu-item>
          <el-menu-item index="/branches">
            <el-icon><OfficeBuilding /></el-icon>
            <span>网点管理</span>
          </el-menu-item>
          <el-menu-item index="/allocations">
            <el-icon><Switch /></el-icon>
            <span>调拨管理</span>
          </el-menu-item>
          <el-menu-item index="/vault">
            <el-icon><Box /></el-icon>
            <span>金库监控</span>
          </el-menu-item>
          <el-menu-item index="/alerts">
            <el-icon><Bell /></el-icon>
            <span>预警中心</span>
          </el-menu-item>
        </el-menu>
      </el-aside>
      <el-container>
        <el-header class="app-header">
          <div class="header-title">商业银行现金调拨与金库库容管理系统</div>
          <div class="header-right">
            <el-badge :value="activeAlertCount" :hidden="activeAlertCount === 0" class="alert-badge">
              <el-button :icon="Bell" circle @click="$router.push('/alerts')" />
            </el-badge>
          </div>
        </el-header>
        <el-main class="app-main">
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { Bell } from '@element-plus/icons-vue'
import { useAlertStore } from './stores/alert'

const route = useRoute()
const alertStore = useAlertStore()

const currentRoute = computed(() => route.path)
const activeAlertCount = computed(() => alertStore.activeAlerts.length)
</script>

<style>
html, body {
  margin: 0;
  padding: 0;
  height: 100%;
}

html.dark {
  --el-bg-color: #1a2332;
  --el-bg-color-overlay: #1e2a3a;
  --el-bg-color-page: #0f1923;
  --el-text-color-primary: #e0e6ed;
  --el-text-color-regular: #b0bec5;
  --el-border-color: #2a3a4e;
  --el-fill-color-blank: #1a2332;
}

#app {
  height: 100%;
}

.app-container {
  height: 100vh;
  background-color: #0f1923;
}

.app-container .el-container {
  height: 100%;
}

.app-aside {
  background-color: #1a2332;
  border-right: 1px solid #2a3a4e;
  overflow-y: auto;
}

.logo-section {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 20px 16px;
  border-bottom: 1px solid #2a3a4e;
}

.logo-text {
  color: #d4a843;
  font-size: 16px;
  font-weight: 600;
}

.app-menu {
  border-right: none !important;
}

.app-menu .el-menu-item {
  height: 50px;
  line-height: 50px;
}

.app-menu .el-menu-item:hover {
  background-color: #243447 !important;
}

.app-menu .el-menu-item.is-active {
  background-color: #243447 !important;
  border-right: 3px solid #d4a843;
}

.app-header {
  background-color: #1a2332;
  border-bottom: 1px solid #2a3a4e;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  height: 60px;
}

.header-title {
  color: #d4a843;
  font-size: 18px;
  font-weight: 600;
  letter-spacing: 2px;
}

.header-right {
  display: flex;
  align-items: center;
}

.alert-badge .el-button {
  background-color: transparent;
  border-color: #2a3a4e;
  color: #b0bec5;
}

.alert-badge .el-button:hover {
  color: #d4a843;
  border-color: #d4a843;
}

.app-main {
  background-color: #0f1923;
  overflow-y: auto;
  padding: 20px;
}
</style>
