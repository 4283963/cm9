import { ref, onUnmounted } from 'vue'

export function useWebSocket(path, onMessage) {
  const ws = ref(null)
  const connected = ref(false)
  const reconnectAttempts = ref(0)
  const maxReconnectAttempts = 10
  const reconnectDelay = 3000
  let reconnectTimer = null

  function getWsUrl() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    return `${protocol}//${window.location.host}${path}`
  }

  function connect() {
    if (ws.value && ws.value.readyState === WebSocket.OPEN) return

    try {
      ws.value = new WebSocket(getWsUrl())

      ws.value.onopen = () => {
        connected.value = true
        reconnectAttempts.value = 0
      }

      ws.value.onmessage = (event) => {
        try {
          const data = JSON.parse(event.data)
          onMessage(data)
        } catch {
          onMessage(event.data)
        }
      }

      ws.value.onclose = () => {
        connected.value = false
        scheduleReconnect()
      }

      ws.value.onerror = () => {
        connected.value = false
      }
    } catch {
      scheduleReconnect()
    }
  }

  function scheduleReconnect() {
    if (reconnectAttempts.value >= maxReconnectAttempts) return
    clearTimeout(reconnectTimer)
    reconnectTimer = setTimeout(() => {
      reconnectAttempts.value++
      connect()
    }, reconnectDelay)
  }

  function disconnect() {
    clearTimeout(reconnectTimer)
    if (ws.value) {
      ws.value.onclose = null
      ws.value.close()
      ws.value = null
    }
    connected.value = false
  }

  function send(data) {
    if (ws.value && ws.value.readyState === WebSocket.OPEN) {
      ws.value.send(typeof data === 'string' ? data : JSON.stringify(data))
    }
  }

  onUnmounted(() => {
    disconnect()
  })

  return {
    ws,
    connected,
    connect,
    disconnect,
    send
  }
}
