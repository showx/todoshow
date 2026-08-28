<template>
  <div>
    <div class="page-head">
      <div>
        <h2>工作台</h2>
        <p class="muted">{{ project.current?.description || '项目概览与近期动态' }}</p>
      </div>
    </div>
    <div class="stats">
      <div class="card stat" @click="go('stories')">
        <div class="k">需求</div>
        <div class="v">{{ stats.storyTotal }}</div>
      </div>
      <div class="card stat" @click="go('tasks')">
        <div class="k">任务</div>
        <div class="v">{{ stats.taskTotal }}</div>
      </div>
      <div class="card stat" @click="go('bugs')">
        <div class="k">缺陷</div>
        <div class="v danger">{{ stats.bugTotal }}</div>
      </div>
      <div class="card stat">
        <div class="k">指派给我</div>
        <div class="v">{{ stats.myAssigned }}</div>
      </div>
    </div>
    <div class="split">
      <section class="card pane">
        <h3>状态分布</h3>
        <div class="bars">
          <div v-for="s in statusRows" :key="s.key" class="bar-row">
            <span>{{ s.label }}</span>
            <div class="progress-bar"><i :style="{ width: pct(s.value) + '%', background: s.color }"></i></div>
            <b>{{ s.value }}</b>
          </div>
        </div>
      </section>
      <section class="card pane">
        <h3>最近更新</h3>
        <div v-if="!stats.recentWorkItems?.length" class="empty">暂无工作项</div>
        <ul class="recent">
          <li v-for="item in stats.recentWorkItems" :key="item.id" @click="open = item.id">
            <span :class="['tag', 'tag-' + item.type]">{{ TYPE_LABEL[item.type] }}</span>
            <span class="t">{{ item.title }}</span>
            <span :class="['tag', 'tag-' + item.status]">{{ STATUS_LABEL[item.status] }}</span>
          </li>
        </ul>
      </section>
    </div>
    <WorkItemDrawer v-if="open" :id="open" @close="onClose" @changed="load" />
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { projectApi } from '../api'
import { useProjectStore } from '../stores/project'
import { STATUS_LABEL, TYPE_LABEL, toast } from '../utils/labels'
import WorkItemDrawer from '../components/WorkItemDrawer.vue'

const route = useRoute()
const router = useRouter()
const project = useProjectStore()
const stats = ref({
  storyTotal: 0,
  taskTotal: 0,
  bugTotal: 0,
  todo: 0,
  inProgress: 0,
  testing: 0,
  done: 0,
  myAssigned: 0,
  recentWorkItems: [],
})
const open = ref(null)

const total = computed(() => stats.value.todo + stats.value.inProgress + stats.value.testing + stats.value.done)
const statusRows = computed(() => [
  { key: 'todo', label: '未开始', value: stats.value.todo, color: '#999' },
  { key: 'doing', label: '进行中', value: stats.value.inProgress, color: '#0052d9' },
  { key: 'test', label: '测试中', value: stats.value.testing, color: '#ed7b2f' },
  { key: 'done', label: '已完成', value: stats.value.done, color: '#00a870' },
])

function pct(n) {
  if (!total.value) return 0
  return Math.round((n / total.value) * 100)
}

function go(name) {
  router.push(`/p/${route.params.projectId}/${name}`)
}

async function load() {
  try {
    const res = await projectApi.dashboard(route.params.projectId)
    stats.value = res.data
  } catch (e) {
    toast(e.message || '加载失败')
  }
}

function onClose(changed) {
  open.value = null
  if (changed) load()
}

onMounted(load)
</script>

<style scoped>
.stats {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
  margin-bottom: 16px;
}
.stat {
  padding: 16px 18px;
  cursor: pointer;
}
.stat .k {
  color: var(--text-secondary);
  font-size: 13px;
}
.stat .v {
  margin-top: 6px;
  font-size: 28px;
  font-weight: 700;
  color: var(--brand);
}
.stat .danger {
  color: var(--danger);
}
.split {
  display: grid;
  grid-template-columns: 1fr 1.2fr;
  gap: 16px;
}
.pane {
  padding: 16px 18px;
}
.pane h3 {
  font-size: 14px;
  margin-bottom: 14px;
}
.bar-row {
  display: grid;
  grid-template-columns: 64px 1fr 28px;
  gap: 10px;
  align-items: center;
  margin-bottom: 12px;
  font-size: 13px;
}
.recent {
  list-style: none;
}
.recent li {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 0;
  border-bottom: 1px solid var(--border-light);
  cursor: pointer;
}
.recent .t {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
@media (max-width: 900px) {
  .stats,
  .split {
    grid-template-columns: 1fr;
  }
}
</style>
