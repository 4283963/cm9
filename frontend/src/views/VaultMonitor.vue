<template>
  <div class="vault-monitor">
    <div class="vault-top">
      <el-card class="panel-card gauge-card">
        <template #header>
          <span class="panel-title">金库库容监控</span>
        </template>
        <VaultGauge
          :percentage="vaultData.percentage || 0"
          :currentAmount="vaultData.currentAmount || 0"
          :totalCapacity="vaultData.totalCapacity || 0"
          height="400px"
        />
      </el-card>
      <div class="vault-config-area">
        <el-card class="panel-card">
          <template #header>
            <span class="panel-title">金库配置</span>
          </template>
          <el-form :model="configForm" label-width="100px" class="config-form">
            <el-form-item label="总容量(万)">
              <el-input-number v-model="configForm.totalCapacity" :precision="0" :min="0" :step="1000" style="width: 100%" />
            </el-form-item>
            <el-form-item label="安全库存(万)">
              <el-input-number v-model="configForm.safeStock" :precision="0" :min="0" :step="500" style="width: 100%" />
            </el-form-item>
            <el-form-item label="预警阈值(%)">
              <el-slider v-model="configForm.warningThreshold" :min="0" :max="100" show-input />
            </el-form-item>
            <el-form-item label="紧急阈值(%)">
              <el-slider v-model="configForm.emergencyThreshold" :min="0" :max="100" show-input />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveConfig" :loading="saving">保存配置</el-button>
            </el-form-item>
          </el-form>
        </el-card>
        <el-card class="panel-card sensor-card">
          <template #header>
            <span class="panel-title">传感器实时数据</span>
          </template>
          <div class="sensor-data">
            <div class="sensor-item">
              <span class="sensor-label">当前现金重量</span>
              <span class="sensor-value">{{ sensorData.cashWeight?.toLocaleString() || '—' }} kg</span>
            </div>
            <div class="sensor-item">
              <span class="sensor-label">尾箱数量</span>
              <span class="sensor-value">{{ sensorData.tailBoxCount ?? '—' }}</span>
            </div>
            <div class="sensor-item">
              <span class="sensor-label">更新时间</span>
              <span class="sensor-value sensor-time">{{ sensorData.lastUpdate || '—' }}</span>
            </div>
          </div>
        </el-card>
      </div>
    </div>

    <el-card class="panel-card" style="margin-top: 16px">
      <template #header>
        <span class="panel-title">传感器历史数据</span>
      </template>
      <el-table :data="sensorHistory" stripe style="width: 100%" :header-cell-style="headerStyle" max-height="350">
        <el-table-column prop="recordedAt" label="时间" width="180" />
        <el-table-column prop="cashWeight" label="现金重量" width="140" align="right">
          <template #default="{ row }">{{ (row.cashWeight / 10000)?.toLocaleString() }}万</template>
        </el-table-column>
        <el-table-column prop="tailBoxCount" label="尾箱数量" width="120" align="right" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getVaultStatus, updateVaultStatus, http } from '../api'
import VaultGauge from '../components/VaultGauge.vue'

const vaultData = ref({})
const sensorData = ref({})
const sensorHistory = ref([])
const saving = ref(false)

const configForm = ref({
  totalCapacity: 0,
  safeStock: 0,
  warningThreshold: 60,
  emergencyThreshold: 80
})

const headerStyle = {
  backgroundColor: '#1e2a3a',
  color: '#b0bec5',
  borderBottom: '1px solid #2a3a4e'
}

async function loadVaultData() {
  try {
    const res = await getVaultStatus()
    const data = res?.data || {}
    vaultData.value = data
    sensorData.value = {
      cashWeight: data.currentCashWeight,
      tailBoxCount: data.currentTailBoxCount,
      lastUpdate: data.updatedAt
    }
    configForm.value = {
      totalCapacity: (data.totalCapacity || 0) / 10000,
      safeStock: (data.safetyStockWeight || 0) / 10000,
      warningThreshold: (data.warningThresholdRatio || 0) * 100,
      emergencyThreshold: (data.criticalThresholdRatio || 0) * 100
    }
    loadSensorHistory()
  } catch {}
}

async function loadSensorHistory() {
  try {
    const res = await http.get('/vault/sensor/history')
    sensorHistory.value = res?.data || []
  } catch {}
}

async function saveConfig() {
  saving.value = true
  try {
    await updateVaultStatus({
      totalCapacity: configForm.value.totalCapacity * 10000,
      safetyStockWeight: configForm.value.safeStock * 10000,
      warningThresholdRatio: configForm.value.warningThreshold / 100,
      criticalThresholdRatio: configForm.value.emergencyThreshold / 100
    })
    ElMessage.success('配置已保存')
    loadVaultData()
  } catch {} finally {
    saving.value = false
  }
}

onMounted(() => {
  loadVaultData()
})
</script>

<style scoped>
.vault-monitor {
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

.vault-top {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.gauge-card {
  display: flex;
  flex-direction: column;
}

.gauge-card :deep(.el-card__body) {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

.vault-config-area {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.config-form {
  max-width: 400px;
}

.sensor-data {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.sensor-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid #2a3a4e;
}

.sensor-item:last-child {
  border-bottom: none;
}

.sensor-label {
  color: #78909c;
  font-size: 14px;
}

.sensor-value {
  color: #d4a843;
  font-size: 18px;
  font-weight: 600;
}

.sensor-time {
  font-size: 13px;
  font-weight: 400;
  color: #78909c;
}

.vault-monitor :deep(.el-table) {
  --el-table-bg-color: #1a2332;
  --el-table-tr-bg-color: #1a2332;
  --el-table-header-bg-color: #1e2a3a;
  --el-table-row-hover-bg-color: #243447;
  --el-table-border-color: #2a3a4e;
  --el-table-text-color: #b0bec5;
  --el-table-header-text-color: #90a4ae;
}

@media (max-width: 1024px) {
  .vault-top {
    grid-template-columns: 1fr;
  }
}
</style>
