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

export default http
