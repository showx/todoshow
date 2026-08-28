<template>
  <div class="auth-page">
    <div class="auth-card">
      <div class="auth-brand">
        <span class="logo">T</span>
        <h1>TodoShow</h1>
        <p>轻量协作待办 · TAPD 简化版</p>
      </div>
      <form @submit.prevent="submit">
        <div class="field">
          <label class="label">用户名</label>
          <input v-model="form.username" class="input" placeholder="请输入用户名" />
        </div>
        <div class="field">
          <label class="label">密码</label>
          <input v-model="form.password" class="input" type="password" placeholder="请输入密码" />
        </div>
        <button class="btn btn-block" :disabled="loading">{{ loading ? '登录中...' : '登录' }}</button>
        <p class="hint">演示账号：admin / admin123</p>
        <p class="switch">没有账号？<router-link to="/register">立即注册</router-link></p>
      </form>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { authApi } from '../api'
import { useUserStore } from '../stores/user'
import { toast } from '../utils/labels'

const router = useRouter()
const route = useRoute()
const user = useUserStore()
const loading = ref(false)
const form = reactive({ username: 'admin', password: 'admin123' })

async function submit() {
  if (!form.username || !form.password) {
    toast('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    const res = await authApi.login(form)
    user.setSession(res.data.token, res.data.user)
    router.push(route.query.redirect || '/projects')
  } catch (e) {
    toast(e.message || '登录失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.auth-page {
  min-height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(160deg, #e8eeff 0%, #f3f3f3 45%, #fff 100%);
}
.auth-card {
  width: 400px;
  padding: 36px 32px 28px;
  background: #fff;
  border-radius: 12px;
  box-shadow: var(--shadow-lg);
}
.auth-brand {
  text-align: center;
  margin-bottom: 24px;
}
.logo {
  width: 44px;
  height: 44px;
  margin: 0 auto 10px;
  border-radius: 10px;
  background: var(--brand);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  font-weight: 700;
}
.auth-brand h1 {
  font-size: 22px;
}
.auth-brand p {
  margin-top: 6px;
  color: var(--text-secondary);
  font-size: 13px;
}
.btn-block {
  width: 100%;
  height: 36px;
  margin-top: 4px;
}
.hint,
.switch {
  margin-top: 14px;
  text-align: center;
  font-size: 13px;
  color: var(--text-secondary);
}
</style>
