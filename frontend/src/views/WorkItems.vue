<template>
  <div>
    <div class="page-head">
      <h2>{{ title }}</h2>
      <button class="btn" @click="showCreate = true">新建{{ title.slice(0, 2) }}</button>
    </div>
    <div class="filters">
      <input v-model="q" class="input search" placeholder="搜索标题或编号" @keyup.enter="load" />
      <select v-model="status" class="select" @change="load">
        <option value="">全部状态</option>
        <option v-for="s in STATUS_ORDER" :key="s" :value="s">{{ STATUS_LABEL[s] }}</option>
      </select>
      <select v-model="priority" class="select" @change="load">
        <option value="">全部优先级</option>
        <option v-for="p in PRIORITY_OPTIONS" :key="p" :value="p">{{ p }}</option>
      </select>
      <select v-model="assigneeId" class="select" @change="load">
        <option value="">全部处理人</option>
        <option value="0">未指派</option>
        <option v-for="m in project.members" :key="m.userId" :value="String(m.userId)">{{ m.user?.nickname }}</option>
      </select>
      <select v-model="iterationId" class="select" @change="load">
        <option value="">全部迭代</option>
        <option value="0">未规划</option>
        <option v-for="it in project.iterations" :key="it.id" :value="String(it.id)">{{ it.name }}</option>
      </select>
      <button class="btn btn-ghost" @click="load">查询</button>
    </div>
    <div class="card">
      <table class="table">
        <thead>
          <tr>
            <th style="width: 110px">ID</th>
            <th>标题</th>
            <th style="width: 90px">状态</th>
            <th style="width: 70px">优先级</th>
            <th style="width: 110px">处理人</th>
            <th style="width: 120px">迭代</th>
            <th style="width: 140px">更新时间</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="!list.length">
            <td colspan="7"><div class="empty">暂无{{ title }}</div></td>
          </tr>
          <tr v-for="item in list" :key="item.id" @click="open = item.id">
            <td class="muted">{{ displayId(item) }}</td>
            <td><a class="title-link" href="javascript:;">{{ item.title }}</a></td>
            <td><span :class="['tag', 'tag-' + item.status]">{{ STATUS_LABEL[item.status] }}</span></td>
            <td><span :class="['tag', 'tag-' + item.priority]">{{ item.priority }}</span></td>
            <td>
              <span class="user-chip" v-if="item.assignee">
                <span class="avatar avatar-sm">{{ initial(item.assignee.nickname) }}</span>
                {{ item.assignee.nickname }}
              </span>
              <span v-else class="muted">未指派</span>
            </td>
            <td>{{ item.iteration?.name || '—' }}</td>
            <td class="muted">{{ formatTime(item.updatedAt) }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="showCreate" class="overlay" @click.self="showCreate = false"></div>
    <div v-if="showCreate" class="modal">
      <div class="modal-head">
        新建{{ title.slice(0, 2) }}
        <button class="btn btn-ghost btn-sm" @click="showCreate = false">关闭</button>
      </div>
      <div class="modal-body">
        <div class="field">
          <label class="label">标题</label>
          <input v-model="form.title" class="input" placeholder="一句话描述" />
        </div>
        <div class="field">
          <label class="label">描述</label>
          <textarea v-model="form.description" class="textarea"></textarea>
        </div>
        <div class="row2">
          <div class="field">
            <label class="label">优先级</label>
            <select v-model="form.priority" class="select">
              <option v-for="p in PRIORITY_OPTIONS" :key="p" :value="p">{{ p }}</option>
            </select>
          </div>
          <div class="field">
            <label class="label">处理人</label>
            <select v-model.number="form.assigneeId" class="select">
              <option :value="0">未指派</option>
              <option v-for="m in project.members" :key="m.userId" :value="m.userId">{{ m.user?.nickname }}</option>
            </select>
          </div>
        </div>
        <div class="field">
          <label class="label">迭代</label>
          <select v-model.number="form.iterationId" class="select">
            <option :value="0">未规划</option>
            <option v-for="it in project.iterations" :key="it.id" :value="it.id">{{ it.name }}</option>
          </select>
        </div>
      </div>
      <div class="modal-foot">
        <button class="btn btn-ghost" @click="showCreate = false">取消</button>
        <button class="btn" @click="create">创建</button>
      </div>
    </div>

    <WorkItemDrawer v-if="open" :id="open" @close="onClose" @changed="load" />
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { workItemApi } from '../api'
import { useProjectStore } from '../stores/project'
import WorkItemDrawer from '../components/WorkItemDrawer.vue'
import {
  TYPE_LABEL,
  STATUS_LABEL,
  STATUS_ORDER,
  PRIORITY_OPTIONS,
  displayId,
  formatTime,
  initial,
  toast,
} from '../utils/labels'

const route = useRoute()
const project = useProjectStore()
const type = computed(() => route.meta.type || 'task')
const title = computed(() => TYPE_LABEL[type.value] + '列表')
const list = ref([])
const q = ref('')
const status = ref('')
const priority = ref('')
const assigneeId = ref('')
const iterationId = ref('')
const open = ref(null)
const showCreate = ref(false)
const form = reactive({
  title: '',
  description: '',
  priority: 'P2',
  assigneeId: 0,
  iterationId: 0,
})

async function load() {
  try {
    const res = await workItemApi.list(route.params.projectId, {
      type: type.value,
      q: q.value || undefined,
      status: status.value || undefined,
      priority: priority.value || undefined,
      assigneeId: assigneeId.value === '' ? undefined : assigneeId.value,
      iterationId: iterationId.value === '' ? undefined : iterationId.value,
    })
    list.value = res.data.list || []
  } catch (e) {
    toast(e.message || '加载失败')
  }
}

onMounted(load)
watch(() => route.meta.type, () => {
  q.value = ''
  status.value = ''
  priority.value = ''
  assigneeId.value = ''
  iterationId.value = ''
  load()
})

async function create() {
  if (!form.title.trim()) {
    toast('请填写标题')
    return
  }
  try {
    await workItemApi.create(route.params.projectId, {
      type: type.value,
      title: form.title.trim(),
      description: form.description,
      priority: form.priority,
      assigneeId: Number(form.assigneeId) || 0,
      iterationId: Number(form.iterationId) || 0,
    })
    showCreate.value = false
    form.title = ''
    form.description = ''
    form.priority = 'P2'
    form.assigneeId = 0
    form.iterationId = 0
    load()
  } catch (e) {
    toast(e.message || '创建失败')
  }
}

function onClose(changed) {
  open.value = null
  if (changed) load()
}
</script>

<style scoped>
.row2 {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.table tr {
  cursor: pointer;
}
</style>
