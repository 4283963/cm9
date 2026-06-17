<template>
  <div class="dashboard">
    <AlertPopup />
    <div class="stat-cards">
      <el-card class="stat-card" shadow="hover">
        <div class="stat-card__content">
          <div class="stat-card__label">金库状态</div>
          <div class="stat-card__value" :style="{ color: vaultStatusColor }">{{ vaultStatusText }}</div>
        </div>
        <div class="stat-card__icon" :style="{ backgroundColor: vaultStatusColor + '22', color: vaultStatusColor }">
          <el-icon :size="28"><Box /></el-icon>
        </div>
      </el-card>
      <el-card class="stat-card" shadow="hover">
        <div class="stat-card__content">
          <div class="stat-card__label">待处理调拨</div>
          <div class="stat-card__value" style="color: #e6a23c">{{ overview.pendingAllocations || 0 }}</div>
        </div>
        <div class="stat-card__icon" style="background-color: rgba(230,162,60,0.13); color: #e6a23c">
          <el-icon :size="28"><Switch /></el-icon>
        </div>
      </el-card>
      <el-card class="stat-card" shadow="hover">
        <div class="stat-card__content">
          <div class="stat-card__label">活跃预警</div>
          <div class="stat-card__value" style="color: #f56c6c">{{ overview.activeAlerts || 0 }}</div>
        </div>
        <div class="stat-card__icon" style="background-color: rgba(245,108,108,0.13); color: #f56c6c">
          <el-icon :size="28"><Bell /></el-icon>
        </div>
      </el-card>
      <el-card class="stat-card" shadow="hover">
        <div class="stat-card__content">
          <div class="stat-card__label">今日调拨总额(万)</div>
          <div class="stat-card__value" style="color: #d4a843">{{ overview.todayTotalAmount?.toLocaleString() || '0' }}</div>
        </div>
        <div class="stat-card__icon" style="background-color: rgba(212,168,67,0.13); color: #d4a843">
          <el-icon :size="28"><Money /></el-icon>
        </div>
      </el-card>
    </div>

    <div class="dashboard-main">
      <div class="dashboard-left">
        <el-card class="panel-card">
          <template #header>
            <span class="panel-title">金库库容</span>
          </template>
          <VaultGauge
            :percentage="vaultData.percentage || 0"
            :currentAmount="vaultData.currentAmount || 0"
            :totalCapacity="vaultData.totalCapacity || 0"
            height="320px"
          />
        </el-card>
      </div>
      <div class="dashboard-right">
        <el-card class="panel-card">
          <template #header>
            <span class="panel-title">近7天趋势</span>
          </template>
          <TrendChart
            :dates="trendData.dates"
            :inAmounts="trendData.inAmounts"
            :outAmounts="trendData.outAmounts"
            :vaultRates="trendData.vaultRates"
          />
        </el-card>
        <el-card class="panel-card">
          <template #header>
            <span class="panel-title">网点调拨概览</span>
          </template>
          <BranchTable :data="branchData" />
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { getDashboardOverview, getDashboardTrends, getBranchRanking, getVaultStatus } from '../api'
import AlertPopup from '../components/AlertPopup.vue'
import VaultGauge from '../components/VaultGauge.vue'
import TrendChart from '../components/TrendChart.vue'
import BranchTable from '../components/BranchTable.vue'
import { useAlertStore } from '../stores/alert'

const alertStore = useAlertStore()

const overview = ref({})
const vaultData = ref({})
const trendData = ref({ dates: [], inAmounts: [], outAmounts: [], vaultRates: [] })
const branchData = ref([])

let refreshTimer = null

const vaultStatusColor = computed(() => {
  const pct = vaultData.value.percentage || 0
  if (pct >= 80) return '#f56c6c'
  if (pct >= 60) return '#e6a23c'
  return '#67c23a'
})

const vaultStatusText = computed(() => {
  const pct = vaultData.value.percentage || 0
  if (pct >= 80) return '紧急'
  if (pct >= 60) return '预警'
  return '正常'
})

async function loadData() {
  try {
    const [ov, vault, trends, branches] = await Promise.allSettled([
      getDashboardOverview(),
      getVaultStatus(),
      getDashboardTrends({ days: 7 }),
      getBranchRanking()
    ])
    if (ov.status === 'fulfilled') overview.value = ov.value?.data || {}
    if (vault.status === 'fulfilled') {
      const v = vault.value?.data || {}
      vaultData.value = v
    }
    if (trends.status === 'fulfilled') trendData.value = trends.value?.data || { dates: [], inAmounts: [], outAmounts: [], vaultRates: [] }
    if (branches.status === 'fulfilled') {
      const list = branches.value?.data || []
      branchData.value = list.map(item => ({
        branchName: item.branchName,
        region: item.area,
        cashPosition: item.netAmount,
        direction: item.netAmount >= 0 ? '调出' : '调入',
        amount: Math.abs(item.netAmount),
        status: item.count > 0 ? '已审核' : '待审核'
      }))
    }
  } catch {}
}

onMounted(() => {
  alertStore.initWebSocket()
  loadData()
  refreshTimer = setInterval(loadData, 30000)
})

onUnmounted(() => {
  clearInterval(refreshTimer)
})
</script>

<style scoped>
.dashboard {
  width: 100%;
}

.stat-cards {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
  margin-bottom: 20px;
}

.stat-card :deep(.el-card__body) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px;
}

.stat-card {
  background-color: #1a2332;
  border-color: #2a3a4e;
}

.stat-card__label {
  color: #78909c;
  font-size: 13px;
  margin-bottom: 8px;
}

.stat-card__value {
  font-size: 28px;
  font-weight: 700;
}

.stat-card__icon {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.dashboard-main {
  display: grid;
  grid-template-columns: 1fr 2fr;
  gap: 16px;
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

.dashboard-right {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

@media (max-width: 1200px) {
  .stat-cards {
    grid-template-columns: repeat(2, 1fr);
  }
  .dashboard-main {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .stat-cards {
    grid-template-columns: 1fr;
  }
}
</style>
