<template>
  <div class="page">
    <header class="topbar">
      <div class="brand">
        <span class="logo">T</span>
        <span>TodoShow</span>
      </div>
      <div class="spacer"></div>
      <div class="user-chip" v-if="user.profile">
        <span class="avatar avatar-sm">{{ initial(user.profile.nickname) }}</span>
        <span>{{ user.profile.nickname }}</span>
        <button class="btn btn-ghost btn-sm" @click="logout">退出</button>
      </div>
    </header>
    <div class="inner">
      <div class="page-head">
        <div>
          <h2>我的项目</h2>
          <p class="muted">选择一个项目进入工作台，或创建一个新项目</p>
        </div>
        <button class="btn" @click="showCreate = true">新建项目</button>
      </div>
      <div v-if="!list.length" class="empty card">
        <strong>还没有项目</strong>
        创建第一个项目，开始管理需求、任务和缺陷
      </div>
      <div class="grid">
        <article v-for="p in list" :key="p.id" class="card proj" @click="open(p)">
          <div class="proj-top">
            <span class="proj-ico">{{ initial(p.name) }}</span>
            <h3>{{ p.name }}</h3>
          </div>
          <p>{{ p.description || '暂无描述' }}</p>
          <div class="proj-foot">
            <span class="user-chip">
              <span class="avatar avatar-sm">{{ initial(p.owner?.nickname) }}</span>
              {{ p.owner?.nickname || '—' }}
            </span>
            <span class="muted">{{ formatTime(p.updatedAt) }}</span>
          </div>
        </article>
      </div>
    </div>

    <div v-if="showCreate" class="overlay" @click.self="showCreate = false"></div>
    <div v-if="showCreate" class="modal">
      <div class="modal-head">
        新建项目
        <button class="btn btn-ghost btn-sm" @click="showCreate = false">关闭</button>
      </div>
      <div class="modal-body">
        <div class="field">
          <label class="label">项目名称</label>
          <input v-model="form.name" class="input" placeholder="例如：移动端改版" />
        </div>
        <div class="field">
          <label class="label">描述</label>
          <textarea v-model="form.description" class="textarea" placeholder="项目目标、范围..."></textarea>
        </div>
      </div>
      <div class="modal-foot">
        <button class="btn btn-ghost" @click="showCreate = false">取消</button>
        <button class="btn" @click="create">创建</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { projectApi } from '../api'
import { useUserStore } from '../stores/user'
import { formatTime, initial, toast } from '../utils/labels'

const router = useRouter()
const user = useUserStore()
const list = ref([])
const showCreate = ref(false)
const form = reactive({ name: '', description: '' })

async function load() {
  try {
    const res = await projectApi.list()
    list.value = res.data || []
  } catch (e) {
    toast(e.message || '加载失败')
  }
}

onMounted(load)

function open(p) {
  router.push(`/p/${p.id}`)
}

async function create() {
  if (!form.name.trim()) {
    toast('请填写项目名称')
    return
  }
  try {
    const res = await projectApi.create({ name: form.name.trim(), description: form.description })
    showCreate.value = false
    form.name = ''
    form.description = ''
    router.push(`/p/${res.data.id}`)
  } catch (e) {
    toast(e.message || '创建失败')
  }
}

function logout() {
  user.logout()
  router.push('/login')
}
</script>

<style scoped>
.page {
  min-height: 100%;
  padding-top: var(--header-h);
}
.topbar {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: var(--header-h);
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 0 20px;
  background: #fff;
  border-bottom: 1px solid var(--border-light);
}
.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 700;
  color: var(--brand);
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
}
.spacer {
  flex: 1;
}
.inner {
  max-width: 1080px;
  margin: 0 auto;
  padding: 28px 24px;
}
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}
.proj {
  padding: 18px;
  cursor: pointer;
  transition: 0.15s;
}
.proj:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-lg);
}
.proj-top {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 8px;
}
.proj-ico {
  width: 36px;
  height: 36px;
  border-radius: 8px;
  background: var(--brand-light);
  color: var(--brand);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 700;
}
.proj h3 {
  font-size: 16px;
}
.proj p {
  min-height: 40px;
  color: var(--text-secondary);
  font-size: 13px;
}
.proj-foot {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid var(--border-light);
}
</style>
