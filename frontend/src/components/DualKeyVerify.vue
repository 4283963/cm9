<template>
  <el-dialog
    v-model="visible"
    title="双人密钥验证"
    width="640px"
    :close-on-click-modal="false"
    :close-on-press-escape="false"
    class="dual-auth-dialog"
    destroy-on-close
  >
    <div class="dual-auth-container">
      <div class="auth-header">
        <el-icon :size="32" color="#d4a843"><Lock /></el-icon>
        <h3>现金交接双人密钥验证</h3>
        <p class="auth-desc">网点行长与押运队长必须同时输入各自的动态密码，验证通过后方可解锁调拨单</p>
      </div>

      <div v-if="phase === 'init'" class="init-phase">
        <el-form :model="initForm" label-width="110px" class="auth-form">
          <el-form-item label="网点行长工号">
            <el-input v-model="initForm.branchManagerCode" placeholder="输入行长工号" />
          </el-form-item>
          <el-form-item label="行长姓名">
            <el-input v-model="initForm.branchManagerName" placeholder="输入行长姓名" />
          </el-form-item>
          <el-form-item label="押运队长工号">
            <el-input v-model="initForm.escortCaptainCode" placeholder="输入押运队长工号" />
          </el-form-item>
          <el-form-item label="队长姓名">
            <el-input v-model="initForm.escortCaptainName" placeholder="输入押运队长姓名" />
          </el-form-item>
        </el-form>
        <el-button type="primary" @click="handleInit" :loading="loading" class="full-btn">
          发起验证（生成动态密码）
        </el-button>
      </div>

      <div v-if="phase === 'tokens'" class="token-phase">
        <div class="token-cards">
          <div class="token-card manager">
            <div class="token-label">🏦 网点行长动态密码</div>
            <div class="token-value">{{ bmToken }}</div>
            <div class="token-hint">请将此密码通过安全渠道发送给网点行长</div>
          </div>
          <div class="token-card captain">
            <div class="token-label">🛡️ 押运队长动态密码</div>
            <div class="token-value">{{ ecToken }}</div>
            <div class="token-hint">请将此密码通过安全渠道发送给押运队长</div>
          </div>
        </div>
        <div class="token-warning">
          <el-icon color="#E6A23C"><WarningFilled /></el-icon>
          动态密码有效期10分钟，请尽快完成验证
        </div>
        <el-button type="primary" @click="phase = 'verify'" class="full-btn">
          双人已收到密码，开始验证
        </el-button>
      </div>

      <div v-if="phase === 'verify'" class="verify-phase">
        <div class="verify-grid">
          <div class="verify-person" :class="{ verified: bmVerified }">
            <div class="person-header">
              <el-icon :size="20"><User /></el-icon>
              <span>网点行长验证</span>
              <el-tag v-if="bmVerified" type="success" size="small">已验证</el-tag>
            </div>
            <div v-if="!bmVerified" class="person-form">
              <el-input v-model="bmInputCode" placeholder="行长工号" size="large" class="person-input" />
              <el-input v-model="bmInputToken" placeholder="动态密码" size="large" type="password" show-password class="person-input" />
              <el-button type="primary" @click="handleVerify('branch_manager')" :loading="loading" class="verify-btn">
                行长验证
              </el-button>
            </div>
          </div>

          <div class="verify-divider">
            <div class="divider-line"></div>
            <span class="divider-text">AND</span>
            <div class="divider-line"></div>
          </div>

          <div class="verify-person" :class="{ verified: ecVerified }">
            <div class="person-header">
              <el-icon :size="20"><Avatar /></el-icon>
              <span>押运队长验证</span>
              <el-tag v-if="ecVerified" type="success" size="small">已验证</el-tag>
            </div>
            <div v-if="!ecVerified" class="person-form">
              <el-input v-model="ecInputCode" placeholder="队长工号" size="large" class="person-input" />
              <el-input v-model="ecInputToken" placeholder="动态密码" size="large" type="password" show-password class="person-input" />
              <el-button type="warning" @click="handleVerify('escort_captain')" :loading="loading" class="verify-btn">
                队长验证
              </el-button>
            </div>
          </div>
        </div>

        <div v-if="bmVerified && ecVerified" class="verify-success">
          <el-icon :size="48" color="#67C23A"><CircleCheckFilled /></el-icon>
          <h3>双人密钥验证通过！</h3>
          <p>调拨单已解锁，可以进行入库操作</p>
        </div>
      </div>
    </div>

    <template #footer>
      <el-button @click="handleClose">{{ phase === 'verify' && bmVerified && ecVerified ? '完成' : '取消' }}</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { Lock, User, Avatar, WarningFilled, CircleCheckFilled } from '@element-plus/icons-vue'
import { initDualAuth, verifyPerson } from '../api'

const props = defineProps({
  allocationId: { type: String, default: '' },
  modelValue: { type: Boolean, default: false }
})

const emit = defineEmits(['update:modelValue', 'verified'])

const visible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val)
})

const phase = ref('init')
const loading = ref(false)
const bmToken = ref('')
const ecToken = ref('')
const bmVerified = ref(false)
const ecVerified = ref(false)

const initForm = ref({
  branchManagerCode: '',
  branchManagerName: '',
  escortCaptainCode: '',
  escortCaptainName: ''
})

const bmInputCode = ref('')
const bmInputToken = ref('')
const ecInputCode = ref('')
const ecInputToken = ref('')

async function handleInit() {
  const f = initForm.value
  if (!f.branchManagerCode || !f.branchManagerName || !f.escortCaptainCode || !f.escortCaptainName) {
    ElMessage.warning('请填写所有工号和姓名')
    return
  }
  loading.value = true
  try {
    const res = await initDualAuth({
      allocationId: props.allocationId,
      branchManagerCode: f.branchManagerCode,
      branchManagerName: f.branchManagerName,
      escortCaptainCode: f.escortCaptainCode,
      escortCaptainName: f.escortCaptainName
    })
    bmToken.value = res?.data?.branchManagerToken || ''
    ecToken.value = res?.data?.escortCaptainToken || ''
    phase.value = 'tokens'
    ElMessage.success('动态密码已生成')
  } catch {} finally {
    loading.value = false
  }
}

async function handleVerify(role) {
  loading.value = true
  try {
    const payload = {
      allocationId: props.allocationId,
      role,
      code: role === 'branch_manager' ? bmInputCode.value : ecInputCode.value,
      token: role === 'branch_manager' ? bmInputToken.value : ecInputToken.value
    }
    if (!payload.code || !payload.token) {
      ElMessage.warning('请输入工号和动态密码')
      loading.value = false
      return
    }
    const res = await verifyPerson(payload)
    if (role === 'branch_manager') {
      bmVerified.value = true
    } else {
      ecVerified.value = true
    }
    if (res?.data?.verificationStatus === '已验证') {
      ElMessage.success('双人验证全部通过，调拨单已解锁！')
      emit('verified')
    } else {
      ElMessage.success(`${role === 'branch_manager' ? '行长' : '队长'}验证通过，等待另一方验证`)
    }
  } catch {} finally {
    loading.value = false
  }
}

function handleClose() {
  if (phase.value === 'verify' && bmVerified.value && ecVerified.value) {
    emit('verified')
  }
  resetForm()
  visible.value = false
}

function resetForm() {
  phase.value = 'init'
  bmToken.value = ''
  ecToken.value = ''
  bmVerified.value = false
  ecVerified.value = false
  initForm.value = { branchManagerCode: '', branchManagerName: '', escortCaptainCode: '', escortCaptainName: '' }
  bmInputCode.value = ''
  bmInputToken.value = ''
  ecInputCode.value = ''
  ecInputToken.value = ''
}
</script>

<style scoped>
.dual-auth-dialog :deep(.el-dialog) {
  background-color: #1a2332;
  border: 1px solid #2a3a4e;
}

.dual-auth-container {
  color: #e0e6ed;
}

.auth-header {
  text-align: center;
  margin-bottom: 24px;
}

.auth-header h3 {
  color: #d4a843;
  margin: 12px 0 8px;
  font-size: 18px;
}

.auth-desc {
  color: #90a4ae;
  font-size: 13px;
  margin: 0;
}

.auth-form :deep(.el-form-item__label) {
  color: #b0bec5;
}

.auth-form :deep(.el-input__wrapper) {
  background-color: #0f1923;
  border-color: #2a3a4e;
}

.full-btn {
  width: 100%;
  margin-top: 16px;
}

.token-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
  margin-bottom: 16px;
}

.token-card {
  background: #0f1923;
  border: 1px solid #2a3a4e;
  border-radius: 8px;
  padding: 20px;
  text-align: center;
}

.token-card.manager {
  border-top: 3px solid #409eff;
}

.token-card.captain {
  border-top: 3px solid #e6a23c;
}

.token-label {
  color: #90a4ae;
  font-size: 13px;
  margin-bottom: 12px;
}

.token-value {
  font-size: 22px;
  font-weight: 700;
  letter-spacing: 3px;
  font-family: 'Courier New', monospace;
  color: #d4a843;
  background: #1a2332;
  padding: 12px;
  border-radius: 6px;
  border: 1px dashed #d4a843;
  word-break: break-all;
}

.token-hint {
  color: #607d8b;
  font-size: 11px;
  margin-top: 8px;
}

.token-warning {
  color: #e6a23c;
  font-size: 13px;
  text-align: center;
  margin-bottom: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}

.verify-grid {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.verify-person {
  background: #0f1923;
  border: 1px solid #2a3a4e;
  border-radius: 8px;
  padding: 16px;
  transition: all 0.3s;
}

.verify-person.verified {
  border-color: #67c23a;
  background: rgba(103, 194, 58, 0.05);
}

.person-header {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 12px;
  font-size: 15px;
  font-weight: 600;
  color: #d4a843;
}

.person-form {
  display: flex;
  gap: 10px;
  align-items: center;
  flex-wrap: wrap;
}

.person-input {
  flex: 1;
  min-width: 140px;
}

.person-input :deep(.el-input__wrapper) {
  background-color: #1a2332;
  border-color: #2a3a4e;
}

.verify-btn {
  min-width: 100px;
}

.verify-divider {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 20px;
}

.divider-line {
  flex: 1;
  height: 1px;
  background: #2a3a4e;
}

.divider-text {
  color: #d4a843;
  font-weight: 700;
  font-size: 14px;
}

.verify-success {
  text-align: center;
  padding: 24px 0 8px;
}

.verify-success h3 {
  color: #67c23a;
  margin: 12px 0 8px;
}

.verify-success p {
  color: #90a4ae;
  font-size: 13px;
}
</style>
