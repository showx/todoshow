<template>
  <div>
    <div class="page-head">
      <h2>迭代</h2>
      <button class="btn" @click="openForm()">新建迭代</button>
    </div>
    <div v-if="!project.iterations.length" class="empty card">暂无迭代，先规划一个 Sprint</div>
    <div class="list">
      <article v-for="it in project.iterations" :key="it.id" class="card iter">
        <div class="iter-head">
          <h3>{{ it.name }}</h3>
          <span :class="['tag', 'tag-' + it.status]">{{ ITER_STATUS_LABEL[it.status] }}</span>
        </div>
        <p class="muted">{{ it.goal || '未填写目标' }}</p>
        <p class="muted">{{ it.startDate || '—' }} ~ {{ it.endDate || '—' }}</p>
        <div class="progress-bar" style="margin: 12px 0">
          <i :style="{ width: progress(it.id) + '%' }"></i>
        </div>
        <div class="iter-foot">
          <span class="muted">完成率 {{ progress(it.id) }}% · {{ counts[it.id]?.done || 0 }}/{{ counts[it.id]?.total || 0 }}</span>
          <div>
            <button class="btn btn-ghost btn-sm" @click="openForm(it)">编辑</button>
            <button class="btn btn-ghost btn-sm" @click="remove(it)">删除</button>
          </div>
        </div>
      </article>
    </div>

    <div v-if="show" class="overlay" @click.self="show = false"></div>
    <div v-if="show" class="modal">
      <div class="modal-head">{{ form.id ? '编辑迭代' : '新建迭代' }}</div>
      <div class="modal-body">
        <div class="field">
          <label class="label">名称</label>
          <input v-model="form.name" class="input" placeholder="Sprint 3" />
        </div>
        <div class="field">
          <label class="label">目标</label>
          <input v-model="form.goal" class="input" />
        </div>
        <div class="row2">
          <div class="field">
            <label class="label">开始日期</label>
            <input v-model="form.startDate" class="input" type="date" />
          </div>
          <div class="field">
            <label class="label">结束日期</label>
            <input v-model="form.endDate" class="input" type="date" />
          </div>
        </div>
        <div class="field">
          <label class="label">状态</label>
          <select v-model="form.status" class="select">
            <option value="planning">规划中</option>
            <option value="active">进行中</option>
            <option value="closed">已关闭</option>
          </select>
        </div>
      </div>
      <div class="modal-foot">
        <button class="btn btn-ghost" @click="show = false">取消</button>
        <button class="btn" @click="save">保存</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { iterationApi, workItemApi } from '../api'
import { useProjectStore } from '../stores/project'
import { ITER_STATUS_LABEL, toast } from '../utils/labels'

const route = useRoute()
const project = useProjectStore()
const counts = ref({})
const show = ref(false)
const form = reactive({ id: 0, name: '', goal: '', startDate: '', endDate: '', status: 'planning' })

async function loadItems() {
  const res = await workItemApi.list(route.params.projectId, {})
  const map = {}
  for (const item of res.data.list || []) {
    if (!item.iterationId) continue
    if (!map[item.iterationId]) map[item.iterationId] = { total: 0, done: 0 }
    map[item.iterationId].total++
    if (item.status === 'done') map[item.iterationId].done++
  }
  counts.value = map
}

onMounted(async () => {
  try {
    await Promise.all([project.refreshIterations(route.params.projectId), loadItems()])
  } catch (e) {
    toast(e.message || '加载失败')
  }
})

function progress(id) {
  const c = counts.value[id]
  if (!c || !c.total) return 0
  return Math.round((c.done / c.total) * 100)
}

function openForm(it) {
  if (it) {
    Object.assign(form, it)
  } else {
    Object.assign(form, { id: 0, name: '', goal: '', startDate: '', endDate: '', status: 'planning' })
  }
  show.value = true
}

async function save() {
  if (!form.name.trim()) {
    toast('请填写名称')
    return
  }
  try {
    if (form.id) {
      await iterationApi.update(form.id, form)
    } else {
      await iterationApi.create(route.params.projectId, form)
    }
    show.value = false
    await project.refreshIterations(route.params.projectId)
  } catch (e) {
    toast(e.message || '保存失败')
  }
}

async function remove(it) {
  if (!confirm(`删除迭代「${it.name}」？关联工作项将变为未规划。`)) return
  try {
    await iterationApi.remove(it.id)
    await Promise.all([project.refreshIterations(route.params.projectId), loadItems()])
  } catch (e) {
    toast(e.message || '删除失败')
  }
}
</script>

<style scoped>
.list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 14px;
}
.iter {
  padding: 16px 18px;
}
.iter-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.iter h3 {
  font-size: 16px;
}
.iter-foot {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.row2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
</style>
