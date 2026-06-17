<template>
  <div class="allocation-manage">
    <el-card class="panel-card">
      <template #header>
        <div class="card-header">
          <span class="panel-title">调拨管理</span>
          <el-button type="primary" @click="showCreateDialog = true">
            <el-icon><Plus /></el-icon> 新建调拨
          </el-button>
        </div>
      </template>
      <div class="filter-bar">
        <el-select v-model="filters.status" placeholder="状态筛选" clearable style="width: 140px">
          <el-option label="待审批" value="待审批" />
          <el-option label="已审批" value="已审批" />
          <el-option label="已完成" value="已完成" />
          <el-option label="已取消" value="已取消" />
        </el-select>
        <el-select v-model="filters.direction" placeholder="方向筛选" clearable style="width: 120px">
          <el-option label="调入" value="调入" />
          <el-option label="调出" value="调出" />
        </el-select>
        <el-date-picker
          v-model="filters.dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="YYYY-MM-DD"
          style="width: 260px"
        />
        <el-button @click="loadAllocations">查询</el-button>
      </div>

      <el-table :data="allocationList" stripe style="width: 100%" :header-cell-style="headerStyle" max-height="500">
        <el-table-column label="来源" min-width="120">
          <template #default="{ row }">
            {{ row.fromVault ? '总行金库' : row.fromBranch?.name || '—' }}
          </template>
        </el-table-column>
        <el-table-column label="去向" min-width="120">
          <template #default="{ row }">
            {{ row.toVault ? '总行金库' : row.toBranch?.name || '—' }}
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="金额(万)" width="120" align="right">
          <template #default="{ row }">{{ (row.amount / 10000)?.toLocaleString() }}</template>
        </el-table-column>
        <el-table-column prop="direction" label="方向" width="90" align="center">
          <template #default="{ row }">
            <el-tag :type="row.direction === '调入' ? 'success' : 'danger'" size="small" effect="dark">
              {{ row.direction }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="170" />
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.status === '待审批'" type="warning" size="small" @click="handleApprove(row)">
              审批
            </el-button>
            <el-button v-if="row.status === '已审批'" type="success" size="small" @click="handleComplete(row)">
              完成
            </el-button>
            <el-button v-if="row.status === '待审批' || row.status === '已审批'" type="danger" size="small" @click="handleCancel(row)">
              取消
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="showCreateDialog" title="新建调拨单" width="520px" class="create-dialog">
      <el-form :model="createForm" label-width="80px">
        <el-form-item label="来源">
          <el-select v-model="createForm.fromBranch" placeholder="选择来源" style="width: 100%">
            <el-option label="总行金库" value="金库" />
            <el-option v-for="b in branches" :key="b.id" :label="b.name" :value="b.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="去向">
          <el-select v-model="createForm.toBranch" placeholder="选择去向" style="width: 100%">
            <el-option label="总行金库" value="金库" />
            <el-option v-for="b in branches" :key="b.id" :label="b.name" :value="b.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="方向">
          <el-select v-model="createForm.direction" style="width: 100%">
            <el-option label="调入" value="调入" />
            <el-option label="调出" value="调出" />
          </el-select>
        </el-form-item>
        <el-form-item label="金额(万)">
          <el-input-number v-model="createForm.amount" :precision="2" :min="0" :step="100" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="creating">确认创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getAllocations, createAllocation, approveAllocation, completeAllocation, cancelAllocation, getBranches } from '../api'

const allocationList = ref([])
const showCreateDialog = ref(false)
const creating = ref(false)

const filters = ref({
  status: '',
  direction: '',
  dateRange: null
})

const createForm = ref({
  fromBranch: '',
  toBranch: '',
  direction: '调入',
  amount: 0
})

const headerStyle = {
  backgroundColor: '#1e2a3a',
  color: '#b0bec5',
  borderBottom: '1px solid #2a3a4e'
}

function statusTagType(status) {
  const map = { '待审批': 'info', '已审批': 'warning', '已完成': 'success', '已取消': 'danger' }
  return map[status] || 'info'
}

function statusLabel(status) {
  return status || ''
}

async function loadAllocations() {
  try {
    const params = {}
    if (filters.value.status) params.status = filters.value.status
    if (filters.value.direction) params.direction = filters.value.direction
    if (filters.value.dateRange && filters.value.dateRange.length === 2) {
      params.startDate = filters.value.dateRange[0]
      params.endDate = filters.value.dateRange[1]
    }
    const res = await getAllocations(params)
    allocationList.value = res?.data?.list || []
  } catch {}
}

async function handleApprove(row) {
  try {
    await ElMessageBox.confirm(`确认审批调拨单 #${row.id}？`, '审批确认')
    await approveAllocation(row.id)
    ElMessage.success('审批成功')
    loadAllocations()
  } catch {}
}

async function handleComplete(row) {
  try {
    await ElMessageBox.confirm(`确认完成调拨单 #${row.id}？`, '完成确认')
    await completeAllocation(row.id)
    ElMessage.success('已完成')
    loadAllocations()
  } catch {}
}

async function handleCancel(row) {
  try {
    await ElMessageBox.confirm(`确认取消调拨单 #${row.id}？`, '取消确认')
    await cancelAllocation(row.id)
    ElMessage.success('已取消')
    loadAllocations()
  } catch {}
}

async function handleCreate() {
  creating.value = true
  try {
    const payload = {
      amount: createForm.value.amount * 10000,
      direction: createForm.value.direction,
      fromVault: createForm.value.fromBranch === '金库',
      toVault: createForm.value.toBranch === '金库'
    }
    if (createForm.value.fromBranch && createForm.value.fromBranch !== '金库') {
      payload.fromBranchId = createForm.value.fromBranch
    }
    if (createForm.value.toBranch && createForm.value.toBranch !== '金库') {
      payload.toBranchId = createForm.value.toBranch
    }
    await createAllocation(payload)
    ElMessage.success('创建成功')
    showCreateDialog.value = false
    createForm.value = { fromBranch: '', toBranch: '', direction: '调入', amount: 0 }
    loadAllocations()
  } catch {} finally {
    creating.value = false
  }
}

const branches = ref([])

async function loadBranchOptions() {
  try {
    const res = await getBranches()
    branches.value = res?.data || []
  } catch {}
}

onMounted(() => {
  loadAllocations()
  loadBranchOptions()
})
</script>

<style scoped>
.allocation-manage {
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

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.filter-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
  flex-wrap: wrap;
}

.allocation-manage :deep(.el-table) {
  --el-table-bg-color: #1a2332;
  --el-table-tr-bg-color: #1a2332;
  --el-table-header-bg-color: #1e2a3a;
  --el-table-row-hover-bg-color: #243447;
  --el-table-border-color: #2a3a4e;
  --el-table-text-color: #b0bec5;
  --el-table-header-text-color: #90a4ae;
}

.create-dialog :deep(.el-dialog) {
  background-color: #1a2332;
  border: 1px solid #2a3a4e;
}
</style>
