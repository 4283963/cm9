<template>
  <div class="alert-center">
    <el-card class="panel-card">
      <template #header>
        <span class="panel-title">预警中心</span>
      </template>
      <div class="filter-bar">
        <el-select v-model="filters.level" placeholder="预警等级" clearable style="width: 140px">
          <el-option label="预警" value="预警" />
          <el-option label="紧急" value="紧急" />
          <el-option label="紧急调拨" value="紧急调拨" />
        </el-select>
        <el-select v-model="filters.resolved" placeholder="是否已解决" clearable style="width: 140px">
          <el-option label="未解决" :value="false" />
          <el-option label="已解决" :value="true" />
        </el-select>
        <el-button @click="loadAlerts">查询</el-button>
      </div>

      <el-table :data="alertList" stripe style="width: 100%" :header-cell-style="headerStyle" max-height="500">
        <el-table-column prop="level" label="等级" width="120" align="center">
          <template #default="{ row }">
            <el-tag :type="levelTagType(row.level)" effect="dark" size="small">{{ levelLabel(row.level) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" min-width="180" />
        <el-table-column prop="message" label="消息" min-width="250" />
        <el-table-column prop="time" label="时间" width="170" />
        <el-table-column prop="resolved" label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="row.resolved ? 'success' : 'danger'" size="small">
              {{ row.resolved ? '已解决' : '未解决' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="!row.resolved"
              type="success"
              size="small"
              @click="handleResolve(row)"
            >
              标记已解决
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getAlerts, resolveAlert } from '../api'
import { useAlertStore } from '../stores/alert'

const alertStore = useAlertStore()
const alertList = ref([])

const filters = ref({
  level: '',
  resolved: null
})

const headerStyle = {
  backgroundColor: '#1e2a3a',
  color: '#b0bec5',
  borderBottom: '1px solid #2a3a4e'
}

function levelTagType(level) {
  const map = { '预警': 'warning', '紧急': 'danger', '紧急调拨': 'danger' }
  return map[level] || 'warning'
}

function levelLabel(level) {
  return level || '预警'
}

async function loadAlerts() {
  try {
    const params = {}
    if (filters.value.level) params.level = filters.value.level
    if (filters.value.resolved !== null && filters.value.resolved !== '') params.isResolved = filters.value.resolved
    const res = await getAlerts(params)
    alertList.value = res?.data?.list || []
    alertStore.fetchAlerts(res?.data?.list || [])
  } catch {}
}

async function handleResolve(row) {
  try {
    await resolveAlert(row.id)
    ElMessage.success('已标记为解决')
    loadAlerts()
  } catch {}
}

onMounted(() => {
  loadAlerts()
})
</script>

<style scoped>
.alert-center {
  width: 100%;
}

.panel-card {
  background-color: #1a2332;
  border-color: #2a3a4e;
}

.panel-title {
  color: #d4a843;
  font-size: 15px;
  font-weight: 600;
}

.filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.alert-center :deep(.el-table) {
  --el-table-bg-color: #1a2332;
  --el-table-tr-bg-color: #1a2332;
  --el-table-header-bg-color: #1e2a3a;
  --el-table-row-hover-bg-color: #243447;
  --el-table-border-color: #2a3a4e;
  --el-table-text-color: #b0bec5;
  --el-table-header-text-color: #90a4ae;
}
</style>
