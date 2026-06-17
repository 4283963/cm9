import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { useWebSocket } from '../composables/useWebSocket'

export const useAlertStore = defineStore('alert', () => {
  const alerts = ref([])
  const latestAlert = ref(null)
  const wsConnected = ref(false)

  const activeAlerts = computed(() => alerts.value.filter(a => !a.resolved))
  const unresolvedCount = computed(() => activeAlerts.value.length)

  let ws = null

  function initWebSocket() {
    ws = useWebSocket('/ws/alerts', (data) => {
      const alert = {
        id: Date.now(),
        level: data.level || 'warning',
        title: data.title || '新预警',
        message: data.message || '',
        time: data.time || new Date().toLocaleString('zh-CN'),
        resolved: false,
        ...data
      }
      alerts.value.unshift(alert)
      latestAlert.value = alert
      wsConnected.value = true
    })

    ws.connect()
  }

  function resolveAlert(id) {
    const alert = alerts.value.find(a => a.id === id)
    if (alert) {
      alert.resolved = true
    }
  }

  function clearLatestAlert() {
    latestAlert.value = null
  }

  function fetchAlerts(list) {
    alerts.value = list
  }

  return {
    alerts,
    latestAlert,
    wsConnected,
    activeAlerts,
    unresolvedCount,
    initWebSocket,
    resolveAlert,
    clearLatestAlert,
    fetchAlerts
  }
})
