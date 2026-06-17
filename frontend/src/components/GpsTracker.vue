<template>
  <el-dialog v-model="visible" title="运钞车 GPS 轨迹" width="700px" class="gps-dialog" destroy-on-close>
    <div class="gps-container">
      <div class="vehicle-info" v-if="vehicle">
        <div class="info-row">
          <span class="info-label">车牌号</span>
          <span class="info-value">{{ vehicle.plateNumber }}</span>
        </div>
        <div class="info-row">
          <span class="info-label">司机</span>
          <span class="info-value">{{ vehicle.driverName }}</span>
        </div>
        <div class="info-row">
          <span class="info-label">状态</span>
          <el-tag :type="vehicleStatusType(vehicle.status)" size="small">{{ vehicle.status }}</el-tag>
        </div>
        <div class="info-row">
          <span class="info-label">最后上报</span>
          <span class="info-value">{{ formatTime(vehicle.lastReport) }}</span>
        </div>
      </div>

      <div class="map-placeholder">
        <div class="map-grid">
          <div class="map-title">实时位置追踪</div>
          <div class="map-content">
            <div v-if="tracks.length === 0" class="no-track">暂无轨迹数据</div>
            <div v-else class="track-visual">
              <div class="track-path">
                <div class="track-start">
                  <span class="track-dot start"></span>
                  <span>金库出发</span>
                </div>
                <div class="track-line"></div>
                <div v-for="(point, idx) in displayTracks" :key="idx" class="track-point">
                  <span class="track-dot mid"></span>
                  <span class="track-info">
                    {{ formatTime(point.recordedAt) }} | {{ point.latitude.toFixed(4) }}, {{ point.longitude.toFixed(4) }}
                    <span v-if="point.speed > 0"> | {{ point.speed.toFixed(0) }}km/h</span>
                  </span>
                </div>
                <div class="track-line"></div>
                <div class="track-end">
                  <span class="track-dot end"></span>
                  <span>网点到达</span>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div class="coord-display" v-if="vehicle && vehicle.currentLat">
          <div class="coord-item">
            <span class="coord-label">LAT</span>
            <span class="coord-value">{{ vehicle.currentLat.toFixed(6) }}</span>
          </div>
          <div class="coord-item">
            <span class="coord-label">LNG</span>
            <span class="coord-value">{{ vehicle.currentLng.toFixed(6) }}</span>
          </div>
        </div>
      </div>

      <div class="gps-actions">
        <el-button @click="loadTracks" :loading="loadingTracks">刷新轨迹</el-button>
        <el-button type="warning" @click="simulateGps" :loading="simulating">模拟GPS上报</el-button>
        <el-button type="success" @click="markArrived" v-if="vehicle && vehicle.status === '运输中'">
          标记到达
        </el-button>
      </div>
    </div>
  </el-dialog>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { getGpsTracks, reportGps, markVehicleArrived } from '../api'

const props = defineProps({
  vehicleId: { type: String, default: '' },
  vehicle: { type: Object, default: null },
  modelValue: { type: Boolean, default: false }
})

const emit = defineEmits(['update:modelValue', 'arrived'])

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const tracks = ref([])
const loadingTracks = ref(false)
const simulating = ref(false)
let simStep = 0

const displayTracks = computed(() => {
  if (tracks.value.length <= 10) return tracks.value
  const step = Math.floor(tracks.value.length / 8)
  const result = []
  for (let i = 0; i < tracks.value.length; i += step) {
    result.push(tracks.value[i])
  }
  if (result[result.length - 1] !== tracks.value[tracks.value.length - 1]) {
    result.push(tracks.value[tracks.value.length - 1])
  }
  return result
})

watch(() => props.modelValue, (val) => {
  if (val && props.vehicleId) {
    loadTracks()
  }
})

async function loadTracks() {
  if (!props.vehicleId) return
  loadingTracks.value = true
  try {
    const res = await getGpsTracks(props.vehicleId, {})
    tracks.value = res?.data || []
  } catch {} finally {
    loadingTracks.value = false
  }
}

async function simulateGps() {
  if (!props.vehicleId) return
  simulating.value = true
  try {
    const baseLat = 30.5728 + (simStep * 0.002)
    const baseLng = 104.0668 + (simStep * 0.003)
    await reportGps({
      vehicleId: props.vehicleId,
      latitude: baseLat,
      longitude: baseLng,
      speed: 40 + Math.random() * 30,
      heading: (simStep * 30) % 360
    })
    simStep++
    ElMessage.success('GPS数据已上报')
    await loadTracks()
  } catch {} finally {
    simulating.value = false
  }
}

async function markArrived() {
  if (!props.vehicleId) return
  try {
    await markVehicleArrived(props.vehicleId)
    ElMessage.success('已标记运钞车到达网点')
    emit('arrived')
  } catch {}
}

function vehicleStatusType(status) {
  const map = { '待命': 'info', '运输中': 'warning', '已到达': 'success' }
  return map[status] || 'info'
}

function formatTime(t) {
  if (!t) return '—'
  return new Date(t).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' })
}
</script>

<style scoped>
.gps-dialog :deep(.el-dialog) {
  background-color: #1a2332;
  border: 1px solid #2a3a4e;
}

.gps-container {
  color: #e0e6ed;
}

.vehicle-info {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px 24px;
  margin-bottom: 20px;
  background: #0f1923;
  padding: 16px;
  border-radius: 8px;
  border: 1px solid #2a3a4e;
}

.info-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.info-label {
  color: #90a4ae;
  font-size: 13px;
  min-width: 70px;
}

.info-value {
  color: #e0e6ed;
  font-size: 14px;
}

.map-placeholder {
  background: #0f1923;
  border: 1px solid #2a3a4e;
  border-radius: 8px;
  overflow: hidden;
  margin-bottom: 16px;
}

.map-grid {
  padding: 16px;
}

.map-title {
  color: #d4a843;
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 12px;
}

.no-track {
  text-align: center;
  color: #607d8b;
  padding: 40px 0;
}

.track-path {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0;
}

.track-start, .track-end, .track-point {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
}

.track-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  flex-shrink: 0;
}

.track-dot.start { background: #67c23a; }
.track-dot.end { background: #f56c6c; }
.track-dot.mid { background: #409eff; }

.track-line {
  width: 2px;
  height: 16px;
  background: #2a3a4e;
  margin-left: 5px;
}

.track-info {
  color: #b0bec5;
  font-size: 12px;
  font-family: 'Courier New', monospace;
}

.coord-display {
  display: flex;
  border-top: 1px solid #2a3a4e;
  padding: 12px 16px;
  gap: 24px;
}

.coord-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.coord-label {
  color: #607d8b;
  font-size: 12px;
  font-weight: 600;
}

.coord-value {
  color: #d4a843;
  font-family: 'Courier New', monospace;
  font-size: 14px;
}

.gps-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
}
</style>
