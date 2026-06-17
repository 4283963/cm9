<template>
  <div class="branch-report">
    <el-card class="panel-card">
      <template #header>
        <span class="panel-title">网点现金头寸上报</span>
      </template>
      <div class="filter-bar">
        <el-select v-model="selectedBranch" placeholder="选择网点" clearable style="width: 220px" @change="loadHistory">
          <el-option v-for="b in branches" :key="b.id" :label="b.name" :value="b.id" />
        </el-select>
        <el-date-picker
          v-model="reportDate"
          type="date"
          placeholder="选择日期"
          value-format="YYYY-MM-DD"
          style="width: 200px"
        />
      </div>

      <el-form :model="form" label-width="100px" class="report-form" :disabled="!selectedBranch">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="期初余额">
              <el-input-number v-model="form.openingBalance" :precision="2" :step="100" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="期末余额">
              <el-input-number v-model="form.closingBalance" :precision="2" :step="100" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="现金收入">
              <el-input-number v-model="form.cashIn" :precision="2" :step="100" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="现金支出">
              <el-input-number v-model="form.cashOut" :precision="2" :step="100" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="净头寸">
              <div class="computed-value" :class="netPosition < 0 ? 'text-danger' : 'text-success'">
                {{ netPosition.toLocaleString() }}
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="建议方向">
              <el-tag :type="netPosition < 0 ? 'success' : 'danger'" effect="dark" size="large">
                {{ netPosition < 0 ? '需调入' : '需调出' }}
              </el-tag>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item>
          <el-button type="primary" @click="submitReport" :loading="submitting" :disabled="!selectedBranch">
            提交上报
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="panel-card" style="margin-top: 16px">
      <template #header>
        <span class="panel-title">历史头寸记录</span>
      </template>
      <el-table :data="historyList" stripe style="width: 100%" :header-cell-style="headerStyle" max-height="400">
        <el-table-column prop="reportDate" label="日期" width="120" />
        <el-table-column prop="openingBalance" label="期初余额" width="130" align="right">
          <template #default="{ row }">{{ row.openingBalance?.toLocaleString() }}</template>
        </el-table-column>
        <el-table-column prop="closingBalance" label="期末余额" width="130" align="right">
          <template #default="{ row }">{{ row.closingBalance?.toLocaleString() }}</template>
        </el-table-column>
        <el-table-column prop="cashIn" label="现金收入" width="120" align="right">
          <template #default="{ row }">{{ row.cashIn?.toLocaleString() }}</template>
        </el-table-column>
        <el-table-column prop="cashOut" label="现金支出" width="120" align="right">
          <template #default="{ row }">{{ row.cashOut?.toLocaleString() }}</template>
        </el-table-column>
        <el-table-column prop="netPosition" label="净头寸" width="120" align="right">
          <template #default="{ row }">
            <span :class="row.netPosition < 0 ? 'text-danger' : 'text-success'">
              {{ row.netPosition?.toLocaleString() }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="direction" label="方向" width="90" align="center">
          <template #default="{ row }">
            <el-tag :type="row.direction === '调入' ? 'success' : 'danger'" size="small" effect="dark">
              {{ row.direction }}
            </el-tag>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getBranches, reportCashPosition, getBranchPositions } from '../api'

const branches = ref([])
const selectedBranch = ref(null)
const reportDate = ref(new Date().toISOString().slice(0, 10))
const submitting = ref(false)
const historyList = ref([])

const form = ref({
  openingBalance: 0,
  closingBalance: 0,
  cashIn: 0,
  cashOut: 0
})

const netPosition = computed(() => {
  const { openingBalance = 0, closingBalance = 0, cashIn = 0, cashOut = 0 } = form.value
  return closingBalance - openingBalance + cashOut - cashIn
})

const headerStyle = {
  backgroundColor: '#1e2a3a',
  color: '#b0bec5',
  borderBottom: '1px solid #2a3a4e'
}

async function loadBranches() {
  try {
    const res = await getBranches()
    branches.value = res?.data || []
  } catch {}
}

async function loadHistory() {
  if (!selectedBranch.value) return
  try {
    const res = await getBranchPositions({ branchId: selectedBranch.value })
    historyList.value = res?.data?.list || []
  } catch {}
}

async function submitReport() {
  if (!selectedBranch.value) return
  submitting.value = true
  try {
    const dir = netPosition.value > 0 ? '调出' : '调入'
    await reportCashPosition({
      branchId: selectedBranch.value,
      reportDate: reportDate.value,
      ...form.value,
      netPosition: netPosition.value,
      direction: dir,
      amount: Math.abs(netPosition.value)
    })
    ElMessage.success('上报成功')
    loadHistory()
  } catch {} finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadBranches()
})
</script>

<style scoped>
.branch-report {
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
  gap: 16px;
  margin-bottom: 20px;
}

.report-form {
  max-width: 700px;
}

.computed-value {
  font-size: 20px;
  font-weight: 700;
  height: 32px;
  line-height: 32px;
}

.text-danger {
  color: #f56c6c;
}

.text-success {
  color: #67c23a;
}

.branch-report :deep(.el-table) {
  --el-table-bg-color: #1a2332;
  --el-table-tr-bg-color: #1a2332;
  --el-table-header-bg-color: #1e2a3a;
  --el-table-row-hover-bg-color: #243447;
  --el-table-border-color: #2a3a4e;
  --el-table-text-color: #b0bec5;
  --el-table-header-text-color: #90a4ae;
}
</style>
