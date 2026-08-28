<template>
  <div class="ws">
    <header class="topbar">
      <div class="brand" @click="$router.push('/projects')">
        <span class="logo">T</span>
        <span>TodoShow</span>
      </div>
      <div class="proj-switch" v-if="project.current">
        <span class="proj-name">{{ project.current.name }}</span>
        <button class="btn btn-ghost btn-sm" @click="$router.push('/projects')">切换项目</button>
      </div>
      <div class="spacer"></div>
      <div class="user-chip" v-if="user.profile">
        <span class="avatar avatar-sm">{{ initial(user.profile.nickname) }}</span>
        <span>{{ user.profile.nickname }}</span>
        <button class="btn btn-ghost btn-sm" @click="logout">退出</button>
      </div>
    </header>
    <aside class="sider">
      <router-link v-for="item in nav" :key="item.to" :to="item.to" class="nav-item">
        <span class="nav-ico" v-html="item.icon"></span>
        {{ item.label }}
      </router-link>
    </aside>
    <main class="main">
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '../stores/user'
import { useProjectStore } from '../stores/project'
import { initial, toast } from '../utils/labels'

const route = useRoute()
const router = useRouter()
const user = useUserStore()
const project = useProjectStore()

const pid = computed(() => route.params.projectId)
const nav = computed(() => {
  const base = `/p/${pid.value}`
  return [
    { to: base, label: '工作台', icon: ico('M3 10h18M5 6h14v12H5z') },
    { to: `${base}/stories`, label: '需求', icon: ico('M4 6h16M4 12h10M4 18h14') },
    { to: `${base}/tasks`, label: '任务', icon: ico('M9 12l2 2 4-4M5 6h14v12H5z') },
    { to: `${base}/bugs`, label: '缺陷', icon: ico('M12 8v4m0 4h.01M5 19h14V5H5z') },
    { to: `${base}/kanban`, label: '看板', icon: ico('M6 5h3v14H6zM11 5h3v9h-3zM16 5h3v12h-3z') },
    { to: `${base}/iterations`, label: '迭代', icon: ico('M4 12a8 8 0 101.5-4.5M4 4v4h4') },
    { to: `${base}/members`, label: '成员', icon: ico('M16 11a4 4 0 10-8 0 4 4 0 008 0zM4 20a8 8 0 0116 0') },
  ]
})

function ico(d) {
  return `<svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.8"><path d="${d}"/></svg>`
}

async function load() {
  try {
    await project.loadWorkspace(pid.value)
  } catch (e) {
    toast(e.message || '无法打开项目')
    router.push('/projects')
  }
}

onMounted(load)
watch(pid, load)

function logout() {
  user.logout()
  router.push('/login')
}
</script>

<style scoped>
.ws {
  min-height: 100%;
  padding-top: var(--header-h);
  padding-left: var(--sidebar-w);
}
.topbar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: var(--header-h);
  z-index: 20;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 0 16px;
  background: #fff;
  border-bottom: 1px solid var(--border-light);
}
.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 700;
  color: var(--brand);
  cursor: pointer;
  min-width: 160px;
}
.logo {
  width: 28px;
  height: 28px;
  border-radius: 6px;
  background: var(--brand);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
}
.proj-switch {
  display: flex;
  align-items: center;
  gap: 8px;
}
.proj-name {
  font-weight: 600;
}
.spacer {
  flex: 1;
}
.sider {
  position: fixed;
  top: var(--header-h);
  left: 0;
  bottom: 0;
  width: var(--sidebar-w);
  background: #fff;
  border-right: 1px solid var(--border-light);
  padding: 12px 8px;
}
.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 40px;
  padding: 0 12px;
  border-radius: 6px;
  color: var(--text);
  margin-bottom: 2px;
}
.nav-item:hover {
  background: #f5f7fa;
}
.nav-item.router-link-exact-active {
  background: var(--brand-light);
  color: var(--brand);
  font-weight: 600;
}
.nav-ico {
  display: flex;
  opacity: 0.85;
}
.main {
  padding: 20px 24px 40px;
  min-height: calc(100vh - var(--header-h));
}
</style>
