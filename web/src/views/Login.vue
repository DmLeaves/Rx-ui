<script setup lang="ts">
import { ref } from 'vue'
import { NCard, NForm, NFormItem, NInput, NButton, useMessage } from 'naive-ui'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const message = useMessage()

const loading = ref(false)
const formData = ref({
  username: '',
  password: ''
})

async function handleLogin() {
  if (loading.value) return
  if (!formData.value.username || !formData.value.password) {
    message.warning('请输入用户名和密码')
    return
  }

  loading.value = true
  try {
    await authStore.login(formData.value.username, formData.value.password)
    message.success('登录成功')
  } catch (error: any) {
    message.error(error.message || '登录失败')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-container">
    <n-card class="login-card">
      <div class="login-brand">
        <img src="/rx.svg" alt="" width="46" height="46">
        <div><h2>登录 Rx-ui</h2><span>节点管理面板</span></div>
      </div>
      <n-form @submit.prevent="handleLogin">
        <n-form-item label="用户名">
          <n-input
            v-model:value="formData.username"
            placeholder="请输入用户名"
            :input-props="{ autocomplete: 'username', name: 'username' }"
          />
        </n-form-item>
        <n-form-item label="密码">
          <n-input
            v-model:value="formData.password"
            type="password"
            placeholder="请输入密码"
            show-password-on="click"
            :input-props="{ autocomplete: 'current-password', name: 'password' }"
          />
        </n-form-item>
        <n-button
          type="primary"
          block
          :loading="loading"
          attr-type="submit"
          size="large"
        >
          登录
        </n-button>
      </n-form>
    </n-card>
  </div>
</template>

<style scoped>
.login-container {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  min-height: 100dvh;
  padding: 18px;
  background: radial-gradient(ellipse at 50% 0, #1c5056, transparent 65%), #102638;
}

.login-card {
  width: min(390px, 100%);
  padding: 8px;
  box-shadow: 0 16px 66px #06182855;
}
.login-brand { display: flex; gap: 15px; align-items: center; margin-bottom: 24px; }
.login-brand span { font-size: 13px; color: var(--muted); }
</style>
