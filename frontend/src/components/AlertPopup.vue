<template>
  <el-dialog
    v-model="visible"
    :width="480"
    :show-close="true"
    :close-on-click-modal="false"
    :close-on-press-escape="true"
    align-center
    class="alert-popup"
    :class="`alert-popup--${alertLevel}`"
    @close="onClose"
  >
    <template #header>
      <div class="alert-popup__header">
        <el-icon :size="24"><WarningFilled /></el-icon>
        <span class="alert-popup__title">{{ alert?.title }}</span>
      </div>
    </template>
    <div class="alert-popup__body">
      <div class="alert-popup__level">
        <el-tag :type="levelTagType" size="large" effect="dark">{{ levelLabel }}</el-tag>
      </div>
      <p class="alert-popup__message">{{ alert?.message }}</p>
      <p class="alert-popup__time">{{ alert?.time }}</p>
    </div>
    <template #footer>
      <el-button @click="onClose">关闭</el-button>
      <el-button type="primary" @click="onAcknowledge">已知晓</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { WarningFilled } from '@element-plus/icons-vue'
import { useAlertStore } from '../stores/alert'

const alertStore = useAlertStore()
const visible = ref(false)
const audioCtx = ref(null)

const alert = computed(() => alertStore.latestAlert)
const alertLevel = computed(() => alert.value?.level || 'warning')

const levelLabel = computed(() => {
  return alertLevel.value || '预警'
})

const levelTagType = computed(() => {
  const map = { '预警': 'warning', '紧急': 'danger', '紧急调拨': 'danger' }
  return map[alertLevel.value] || 'warning'
})

watch(() => alertStore.latestAlert, (val) => {
  if (val && !val.resolved) {
    visible.value = true
    playAlertSound()
  }
})

function playAlertSound() {
  try {
    const ctx = new (window.AudioContext || window.webkitAudioContext)()
    audioCtx.value = ctx
    const oscillator = ctx.createOscillator()
    const gainNode = ctx.createGain()
    oscillator.connect(gainNode)
    gainNode.connect(ctx.destination)
    oscillator.type = 'sine'
    oscillator.frequency.value = alertLevel.value === 'emergency' ? 880 : alertLevel.value === 'urgent' ? 660 : 440
    gainNode.gain.value = 0.3
    oscillator.start()
    setTimeout(() => {
      oscillator.stop()
      ctx.close()
    }, 500)
  } catch {}
}

function onClose() {
  visible.value = false
  alertStore.clearLatestAlert()
}

function onAcknowledge() {
  if (alert.value) {
    alertStore.resolveAlert(alert.value.id)
  }
  onClose()
}
</script>

<style>
.alert-popup .el-dialog {
  border-radius: 12px;
  border: 1px solid #2a3a4e;
}

.alert-popup--warning .el-dialog {
  border-top: 4px solid #e6a23c;
}

.alert-popup--urgent .el-dialog {
  border-top: 4px solid #f56c6c;
}

.alert-popup--emergency .el-dialog {
  border-top: 4px solid #8b0000;
}

.alert-popup__header {
  display: flex;
  align-items: center;
  gap: 10px;
}

.alert-popup--warning .alert-popup__header .el-icon {
  color: #e6a23c;
}

.alert-popup--urgent .alert-popup__header .el-icon {
  color: #f56c6c;
}

.alert-popup--emergency .alert-popup__header .el-icon {
  color: #8b0000;
}

.alert-popup__title {
  font-size: 16px;
  font-weight: 600;
  color: #e0e6ed;
}

.alert-popup__body {
  padding: 10px 0;
}

.alert-popup__level {
  margin-bottom: 16px;
}

.alert-popup__message {
  color: #b0bec5;
  font-size: 14px;
  line-height: 1.6;
  margin-bottom: 12px;
}

.alert-popup__time {
  color: #78909c;
  font-size: 12px;
}
</style>
