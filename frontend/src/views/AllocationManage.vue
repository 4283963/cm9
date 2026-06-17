<template>
  <div class="allocation-manage">
    <el-card class="panel-card">
      <template #header>
        <div class="card-header">
          <span class="panel-title">调拨管理</span>
          <div class="header-actions">
            <el-button type="success" @click="showVehicleDialog = true">
              <el-icon><Van /></el-icon> 运钞车管理
            </el-button>
            <el-button type="primary" @click="showCreateDialog = true">
              <el-icon><Plus /></el-icon> 新建调拨
            </el-button>
          </div>
        </div>
      </template>
      <div class="filter-bar">
        <el-select v-model="filters.status" placeholder="状态筛选" clearable style="width: 140px">
          <el-option label="待审批" value="待审批" />
          <el-option label="在途" value="在途" />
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
        <el-table-column label="来源" min-width="110">
          <template #default="{ row }">
            {{ row.fromVault ? '总行金库' : row.fromBranch?.name || '—' }}
          </template>
        </el-table-column>
        <el-table-column label="去向" min-width="110">
          <template #default="{ row }">
            {{ row.toVault ? '总行金库' : row.toBranch?.name || '—' }}
          </template>
        </el-table-column>
        <el-table-column prop="amount" label="金额(万)" width="110" align="right">
          <template #default="{ row }">{{ (row.amount / 10000)?.toLocaleString() }}</template>
        </el-table-column>
        <el-table-column prop="direction" label="方向" width="80" align="center">
          <template #default="{ row }">
            <el-tag :type="row.direction === '调入' ? 'success' : 'danger'" size="small" effect="dark">
              {{ row.direction }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="90" align="center">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="验证" width="90" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.verificationStatus && row.verificationStatus !== '无需验证'"
              :type="verifyTagType(row.verificationStatus)" size="small" effect="plain">
              {{ row.verificationStatus }}
            </el-tag>
            <span v-else style="color:#607d8b">—</span>
          </template>
        </el-table-column>
        <el-table-column label="运钞车" width="100" align="center">
          <template #default="{ row }">
            <el-button v-if="row.vehicleId" link type="primary" size="small" @click="openGps(row)">
              <el-icon><Location /></el-icon> 追踪
            </el-button>
            <span v-else style="color:#607d8b">—</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.status === '待审批'" type="warning" size="small" @click="handleApprove(row)">
              审批出库
            </el-button>
            <el-button v-if="row.status === '在途' && row.verificationStatus === '待验证'" type="danger" size="small"
              @click="openDualAuth(row)">
              双人验证
            </el-button>
            <el-button v-if="row.status === '在途' && row.verificationStatus === '已验证'" type="success" size="small"
              @click="handleComplete(row)">
              确认入库
            </el-button>
            <el-button v-if="row.status === '在途' && !row.vehicleId" type="info" size="small"
              @click="openDispatch(row)">
              派车
            </el-button>
            <el-button v-if="row.status === '待审批' || row.status === '在途'" type="danger" size="small" @click="handleCancel(row)">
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

    <el-dialog v-model="showDispatchDialog" title="派车出库" width="440px" class="create-dialog">
      <el-form label-width="80px">
        <el-form-item label="调拨单">
          <el-input :model-value="dispatchTarget?.id?.substring(0,12) + '...'" disabled />
        </el-form-item>
        <el-form-item label="运钞车">
          <el-select v-model="selectedVehicleId" placeholder="选择运钞车" style="width: 100%">
            <el-option v-for="v in availableVehicles" :key="v.id" :label="`${v.plateNumber} (${v.driverName})`" :value="v.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDispatchDialog = false">取消</el-button>
        <el-button type="primary" @click="handleDispatch" :loading="dispatching">确认派车</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showVehicleDialog" title="运钞车管理" width="560px" class="create-dialog">
      <div class="vehicle-list">
        <el-table :data="vehicles" stripe size="small" :header-cell-style="headerStyle">
          <el-table-column prop="plateNumber" label="车牌号" width="120" />
          <el-table-column prop="driverName" label="司机" width="100" />
          <el-table-column prop="status" label="状态" width="90">
            <template #default="{ row }">
              <el-tag :type="{ '待命': 'info', '运输中': 'warning', '已到达': 'success' }[row.status] || 'info'" size="small">
                {{ row.status }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100">
            <template #default="{ row }">
              <el-button link type="primary" size="small" @click="openGpsForVehicle(row)">GPS</el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <el-divider />
      <h4 style="color:#d4a843; margin-bottom:12px">新增运钞车</h4>
      <el-form :model="vehicleForm" label-width="80px" size="small">
        <el-form-item label="车牌号">
          <el-input v-model="vehicleForm.plateNumber" placeholder="如: 川A·12345" />
        </el-form-item>
        <el-form-item label="司机">
          <el-input v-model="vehicleForm.driverName" placeholder="司机姓名" />
        </el-form-item>
        <el-form-item label="GPS设备">
          <el-input v-model="vehicleForm.gpsDeviceId" placeholder="设备编号" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button type="primary" @click="handleCreateVehicle" :loading="creatingVehicle">添加车辆</el-button>
      </template>
    </el-dialog>

    <DualKeyVerify
      v-model="showDualAuth"
      :allocation-id="currentAllocationId"
      @verified="handleDualAuthVerified"
    />

    <GpsTracker
      v-model="showGps"
      :vehicle-id="currentVehicleId"
      :vehicle="currentVehicle"
      @arrived="loadAllocations"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Van, Location } from '@element-plus/icons-vue'
import {
  getAllocations, createAllocation, approveAllocation, completeAllocation, cancelAllocation,
  getBranches, getVehicles, createVehicle, dispatchVehicle
} from '../api'
import DualKeyVerify from '../components/DualKeyVerify.vue'
import GpsTracker from '../components/GpsTracker.vue'

const allocationList = ref([])
const showCreateDialog = ref(false)
const creating = ref(false)
const showDispatchDialog = ref(false)
const dispatchTarget = ref(null)
const selectedVehicleId = ref('')
const dispatching = ref(false)
const showVehicleDialog = ref(false)
const vehicles = ref([])
const creatingVehicle = ref(false)
const showDualAuth = ref(false)
const currentAllocationId = ref('')
const showGps = ref(false)
const currentVehicleId = ref('')
const currentVehicle = ref(null)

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

const vehicleForm = ref({
  plateNumber: '',
  driverName: '',
  gpsDeviceId: ''
})

const headerStyle = {
  backgroundColor: '#1e2a3a',
  color: '#b0bec5',
  borderBottom: '1px solid #2a3a4e'
}

const availableVehicles = ref([])

function statusTagType(status) {
  const map = { '待审批': 'info', '在途': 'warning', '已完成': 'success', '已取消': 'danger' }
  return map[status] || 'info'
}

function statusLabel(status) {
  return status || ''
}

function verifyTagType(vs) {
  const map = { '待验证': 'danger', '验证中': 'warning', '已验证': 'success', '已过期': 'info' }
  return map[vs] || 'info'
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
    await ElMessageBox.confirm(
      `审批通过后，调拨单将切换为"在途"状态，需派车并完成双人密钥验证后方可入库。确认审批？`,
      '审批确认'
    )
    await approveAllocation(row.id)
    ElMessage.success('审批成功，调拨单已进入在途状态')
    loadAllocations()
  } catch {}
}

async function handleComplete(row) {
  try {
    await ElMessageBox.confirm(`确认完成调拨单入库？`, '入库确认')
    await completeAllocation(row.id)
    ElMessage.success('入库完成')
    loadAllocations()
  } catch {}
}

async function handleCancel(row) {
  try {
    await ElMessageBox.confirm(`确认取消调拨单？`, '取消确认')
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

function openDispatch(row) {
  dispatchTarget.value = row
  selectedVehicleId.value = ''
  loadAvailableVehicles()
  showDispatchDialog.value = true
}

async function loadAvailableVehicles() {
  try {
    const res = await getVehicles()
    vehicles.value = res?.data || []
    availableVehicles.value = vehicles.value.filter(v => v.status === '待命')
  } catch {}
}

async function handleDispatch() {
  if (!selectedVehicleId.value) {
    ElMessage.warning('请选择运钞车')
    return
  }
  dispatching.value = true
  try {
    await dispatchVehicle({
      vehicleId: selectedVehicleId.value,
      allocationId: dispatchTarget.value.id
    })
    ElMessage.success('运钞车已派出，调拨单已切换为在途锁定状态')
    showDispatchDialog.value = false
    loadAllocations()
  } catch {} finally {
    dispatching.value = false
  }
}

function openDualAuth(row) {
  currentAllocationId.value = row.id
  showDualAuth.value = true
}

function handleDualAuthVerified() {
  ElMessage.success('双人验证通过，调拨单已解锁，可以进行入库操作')
  loadAllocations()
}

function openGps(row) {
  const vehicle = vehicles.value.find(v => v.id === row.vehicleId)
  if (!vehicle && row.vehicleId) {
    loadAvailableVehicles().then(() => {
      const v = vehicles.value.find(v2 => v2.id === row.vehicleId)
      currentVehicle.value = v || null
      currentVehicleId.value = row.vehicleId || ''
      showGps.value = true
    })
  } else {
    currentVehicle.value = vehicle || null
    currentVehicleId.value = row.vehicleId || ''
    showGps.value = true
  }
}

function openGpsForVehicle(v) {
  currentVehicle.value = v
  currentVehicleId.value = v.id
  showGps.value = true
}

async function handleCreateVehicle() {
  if (!vehicleForm.value.plateNumber) {
    ElMessage.warning('请输入车牌号')
    return
  }
  creatingVehicle.value = true
  try {
    await createVehicle(vehicleForm.value)
    ElMessage.success('运钞车已添加')
    vehicleForm.value = { plateNumber: '', driverName: '', gpsDeviceId: '' }
    loadAvailableVehicles()
  } catch {} finally {
    creatingVehicle.value = false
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
  loadAvailableVehicles()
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

.header-actions {
  display: flex;
  gap: 10px;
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

.vehicle-list {
  margin-bottom: 12px;
}

.vehicle-list :deep(.el-table) {
  --el-table-bg-color: #0f1923;
  --el-table-tr-bg-color: #0f1923;
  --el-table-header-bg-color: #1e2a3a;
  --el-table-row-hover-bg-color: #1a2332;
  --el-table-border-color: #2a3a4e;
  --el-table-text-color: #b0bec5;
  --el-table-header-text-color: #90a4ae;
}
</style>
