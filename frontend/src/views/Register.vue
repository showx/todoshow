<template>
  <div class="auth-page">
    <div class="auth-card">
      <div class="auth-brand">
        <span class="logo">T</span>
        <h1>创建账号</h1>
        <p>加入 TodoShow，开始协作</p>
      </div>
      <form @submit.prevent="submit">
        <div class="field">
          <label class="label">用户名</label>
          <input v-model="form.username" class="input" placeholder="至少 3 个字符" />
        </div>
        <div class="field">
          <label class="label">昵称</label>
          <input v-model="form.nickname" class="input" placeholder="显示名称" />
        </div>
        <div class="field">
          <label class="label">邮箱</label>
          <input v-model="form.email" class="input" placeholder="选填" />
        </div>
        <div class="field">
          <label class="label">密码</label>
          <input v-model="form.password" class="input" type="password" placeholder="至少 6 位" />
        </div>
        <button class="btn btn-block" :disabled="loading">{{ loading ? '注册中...' : '注册' }}</button>
        <p class="switch">已有账号？<router-link to="/login">去登录</router-link></p>
      </form>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { authApi } from '../api'
import { useUserStore } from '../stores/user'
import { toast } from '../utils/labels'

const router = useRouter()
const user = useUserStore()
const loading = ref(false)
const form = reactive({ username: '', nickname: '', email: '', password: '' })

async function submit() {
  loading.value = true
  try {
    const res = await authApi.register(form)
    user.setSession(res.data.token, res.data.user)
    router.push('/projects')
  } catch (e) {
    toast(e.message || '注册失败')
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
}
.switch {
  margin-top: 14px;
  text-align: center;
  font-size: 13px;
  color: var(--text-secondary);
}
</style>
