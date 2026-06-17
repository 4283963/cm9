<template>
  <div class="branch-table">
    <el-table :data="data" stripe style="width: 100%" max-height="400" :header-cell-style="headerStyle">
      <el-table-column prop="branchName" label="网点名称" min-width="120" />
      <el-table-column prop="region" label="区域" width="100" />
      <el-table-column prop="cashPosition" label="当日头寸(万)" width="130" align="right">
        <template #default="{ row }">
          <span :class="row.cashPosition < 0 ? 'text-danger' : 'text-success'">
            {{ row.cashPosition?.toLocaleString() }}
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
      <el-table-column prop="amount" label="金额(万)" width="120" align="right">
        <template #default="{ row }">
          {{ row.amount?.toLocaleString() }}
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="100" align="center">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
    </el-table>
  </div>
</template>

<script setup>
defineProps({
  data: { type: Array, default: () => [] }
})

const headerStyle = {
  backgroundColor: '#1e2a3a',
  color: '#b0bec5',
  borderBottom: '1px solid #2a3a4e'
}

function statusTagType(status) {
  const map = { '待审核': 'info', '已审核': 'warning', '已调拨': 'success' }
  return map[status] || 'info'
}

function statusLabel(status) {
  return status || ''
}
</script>

<style scoped>
.branch-table :deep(.el-table) {
  --el-table-bg-color: #1a2332;
  --el-table-tr-bg-color: #1a2332;
  --el-table-header-bg-color: #1e2a3a;
  --el-table-row-hover-bg-color: #243447;
  --el-table-border-color: #2a3a4e;
  --el-table-text-color: #b0bec5;
  --el-table-header-text-color: #90a4ae;
}

.text-danger {
  color: #f56c6c;
}

.text-success {
  color: #67c23a;
}
</style>
