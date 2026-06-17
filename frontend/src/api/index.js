import axios from 'axios'
import { ElMessage } from 'element-plus'

const http = axios.create({
  baseURL: '/api',
  timeout: 15000,
  headers: { 'Content-Type': 'application/json' }
})

http.interceptors.response.use(
  (response) => {
    const res = response.data
    if (res.code !== undefined && res.code !== 0) {
      ElMessage.error(res.message || '请求失败')
      return Promise.reject(new Error(res.message || '请求失败'))
    }
    return res
  },
  (error) => {
    const msg = error.response?.data?.message || error.message || '请求失败'
    ElMessage.error(msg)
    return Promise.reject(error)
  }
)

export const getBranches = () => http.get('/branches')
export const reportCashPosition = (data) => http.post('/branches/position', data)
export const getBranchPositions = (params) => http.get('/branches/positions', { params })

export const getVaultStatus = () => http.get('/vault/status')
export const updateVaultStatus = (data) => http.put('/vault/status', data)
export const reportSensorData = (data) => http.post('/vault/sensor', data)

export const getAllocations = (params) => http.get('/allocations', { params })
export const createAllocation = (data) => http.post('/allocations', data)
export const approveAllocation = (id) => http.put(`/allocations/${id}/approve`)
export const completeAllocation = (id) => http.put(`/allocations/${id}/complete`)
export const cancelAllocation = (id) => http.put(`/allocations/${id}/cancel`)

export const getDashboardOverview = () => http.get('/dashboard/overview')
export const getDashboardTrends = (params) => http.get('/dashboard/trends', { params })
export const getBranchRanking = (params) => http.get('/dashboard/ranking', { params })

export const getAlerts = (params) => http.get('/alerts', { params })
export const resolveAlert = (id) => http.put(`/alerts/${id}/resolve`)

export const getVehicles = () => http.get('/transport/vehicles')
export const createVehicle = (data) => http.post('/transport/vehicles', data)
export const reportGps = (data) => http.post('/transport/gps', data)
export const getGpsTracks = (vehicleId, params) => http.get(`/transport/gps/${vehicleId}`, { params })
export const dispatchVehicle = (data) => http.post('/transport/dispatch', data)
export const markVehicleArrived = (vehicleId) => http.put(`/transport/vehicles/${vehicleId}/arrive`)
export const checkVehicleArrival = (vehicleId, params) => http.get(`/transport/vehicles/${vehicleId}/check-arrival`, { params })

export const initDualAuth = (data) => http.post('/dual-auth/init', data)
export const verifyPerson = (data) => http.post('/dual-auth/verify', data)
export const getDualAuthStatus = (allocationId) => http.get(`/dual-auth/status/${allocationId}`)

export default http
