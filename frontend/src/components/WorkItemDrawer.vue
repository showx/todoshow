<template>
  <Teleport to="body">
    <div class="overlay" @click="close"></div>
    <aside class="drawer">
      <div class="drawer-head">
        <div>
          <span :class="['tag', 'tag-' + form.type]">{{ TYPE_LABEL[form.type] }}</span>
          <span class="id">{{ displayId(form) }}</span>
        </div>
        <div class="actions">
          <button class="btn btn-danger btn-sm" @click="remove">删除</button>
          <button class="btn btn-ghost btn-sm" @click="close">关闭</button>
        </div>
      </div>
      <div class="drawer-body" v-if="loaded">
        <input v-model="form.title" class="title-input" @blur="save" />
        <div class="meta">
          <div class="field">
            <label class="label">状态</label>
            <select v-model="form.status" class="select" @change="save">
              <option v-for="s in STATUS_ORDER" :key="s" :value="s">{{ STATUS_LABEL[s] }}</option>
            </select>
          </div>
          <div class="field">
            <label class="label">优先级</label>
            <select v-model="form.priority" class="select" @change="save">
              <option v-for="p in PRIORITY_OPTIONS" :key="p" :value="p">{{ p }}</option>
            </select>
          </div>
          <div class="field">
            <label class="label">处理人</label>
            <select :value="form.assigneeId || 0" class="select" @change="onAssignee">
              <option :value="0">未指派</option>
              <option v-for="m in project.members" :key="m.userId" :value="m.userId">{{ m.user?.nickname }}</option>
            </select>
          </div>
          <div class="field">
            <label class="label">迭代</label>
            <select :value="form.iterationId || 0" class="select" @change="onIteration">
              <option :value="0">未规划</option>
              <option v-for="it in project.iterations" :key="it.id" :value="it.id">{{ it.name }}</option>
            </select>
          </div>
        </div>
        <div class="field">
          <label class="label">描述</label>
          <textarea v-model="form.description" class="textarea" rows="6" @blur="save" placeholder="补充说明、验收标准..."></textarea>
        </div>
        <div class="people muted">
          创建人 {{ form.creator?.nickname || '—' }} · {{ formatTime(form.createdAt) }}
        </div>
        <h4>评论</h4>
        <ul class="comments">
          <li v-for="c in comments" :key="c.id">
            <span class="avatar avatar-sm">{{ initial(c.user?.nickname) }}</span>
            <div>
              <div class="c-h">
                <b>{{ c.user?.nickname }}</b>
                <span class="muted">{{ formatTime(c.createdAt) }}</span>
              </div>
              <p>{{ c.content }}</p>
            </div>
          </li>
        </ul>
        <div class="comment-box">
          <textarea v-model="comment" class="textarea" rows="3" placeholder="发表评论"></textarea>
          <button class="btn btn-sm" @click="addComment">发送</button>
        </div>
      </div>
    </aside>
  </Teleport>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { workItemApi } from '../api'
import { useProjectStore } from '../stores/project'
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

const props = defineProps({ id: { type: Number, required: true } })
const emit = defineEmits(['close', 'changed'])
const project = useProjectStore()
const loaded = ref(false)
const changed = ref(false)
const comments = ref([])
const comment = ref('')
const form = reactive({
  id: 0,
  number: 0,
  type: 'task',
  title: '',
  description: '',
  status: 'todo',
  priority: 'P2',
  assigneeId: 0,
  iterationId: 0,
  creator: null,
  createdAt: '',
})

async function load() {
  const [item, cms] = await Promise.all([workItemApi.get(props.id), workItemApi.comments(props.id)])
  Object.assign(form, item.data, {
    assigneeId: item.data.assigneeId || 0,
    iterationId: item.data.iterationId || 0,
    description: item.data.description || '',
  })
  comments.value = cms.data || []
  loaded.value = true
}

onMounted(async () => {
  try {
    await load()
  } catch (e) {
    toast(e.message || '加载失败')
    emit('close')
  }
})

function payload() {
  return {
    type: form.type,
    title: form.title,
    description: form.description,
    status: form.status,
    priority: form.priority,
    assigneeId: Number(form.assigneeId) || 0,
    iterationId: Number(form.iterationId) || 0,
  }
}

async function save() {
  try {
    const res = await workItemApi.update(form.id, payload())
    Object.assign(form, res.data, {
      assigneeId: res.data.assigneeId || 0,
      iterationId: res.data.iterationId || 0,
    })
    changed.value = true
    emit('changed')
  } catch (e) {
    toast(e.message || '保存失败')
  }
}

function onAssignee(e) {
  form.assigneeId = Number(e.target.value)
  save()
}

function onIteration(e) {
  form.iterationId = Number(e.target.value)
  save()
}

async function addComment() {
  if (!comment.value.trim()) return
  try {
    const res = await workItemApi.addComment(form.id, comment.value.trim())
    comments.value.push(res.data)
    comment.value = ''
  } catch (e) {
    toast(e.message || '评论失败')
  }
}

function close() {
  emit('close', changed.value)
}

async function remove() {
  if (!confirm('确定删除该工作项？')) return
  try {
    await workItemApi.remove(form.id)
    emit('close', true)
  } catch (e) {
    toast(e.message || '删除失败')
  }
}
</script>

<style scoped>
.actions {
  display: flex;
  gap: 8px;
}
.id {
  margin-left: 8px;
  color: var(--text-secondary);
  font-family: ui-monospace, Consolas, monospace;
  font-size: 13px;
}
.title-input {
  width: 100%;
  border: none;
  font-size: 18px;
  font-weight: 600;
  outline: none;
  margin-bottom: 16px;
  padding: 4px 0;
  border-bottom: 1px solid transparent;
}
.title-input:focus {
  border-bottom-color: var(--brand);
}
.meta {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px 12px;
}
.people {
  margin: 4px 0 18px;
}
h4 {
  margin-bottom: 10px;
}
.comments {
  list-style: none;
}
.comments li {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}
.c-h {
  display: flex;
  gap: 8px;
  align-items: baseline;
}
.comment-box {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 8px;
  margin-top: 8px;
}
</style>
