<template>
  <div class="kanban-page">
    <div class="page-head">
      <h2>看板</h2>
      <div class="filters" style="margin: 0">
        <select v-model="type" class="select" @change="load">
          <option value="">全部类型</option>
          <option value="story">需求</option>
          <option value="task">任务</option>
          <option value="bug">缺陷</option>
        </select>
        <select v-model="iterationId" class="select" @change="load">
          <option value="">全部迭代</option>
          <option v-for="it in project.iterations" :key="it.id" :value="String(it.id)">{{ it.name }}</option>
        </select>
      </div>
    </div>
    <div class="board">
      <section v-for="col in STATUS_ORDER" :key="col" class="col" @dragover.prevent @drop="onDrop(col)">
        <header>
          <span :class="['tag', 'tag-' + col]">{{ STATUS_LABEL[col] }}</span>
          <b>{{ (board[col] || []).length }}</b>
        </header>
        <article
          v-for="item in board[col]"
          :key="item.id"
          class="card item"
          draggable="true"
          @dragstart="onDrag(item)"
          @click="open = item.id"
        >
          <div class="item-top">
            <span :class="['tag', 'tag-' + item.type]">{{ TYPE_LABEL[item.type] }}</span>
            <span :class="['tag', 'tag-' + item.priority]">{{ item.priority }}</span>
          </div>
          <h4>{{ item.title }}</h4>
          <div class="item-foot">
            <span class="muted">{{ displayId(item) }}</span>
            <span class="avatar avatar-sm" v-if="item.assignee" :title="item.assignee.nickname">
              {{ initial(item.assignee.nickname) }}
            </span>
          </div>
        </article>
      </section>
    </div>
    <WorkItemDrawer v-if="open" :id="open" @close="onClose" @changed="load" />
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { workItemApi } from '../api'
import { useProjectStore } from '../stores/project'
import WorkItemDrawer from '../components/WorkItemDrawer.vue'
import { TYPE_LABEL, STATUS_LABEL, STATUS_ORDER, displayId, initial, toast } from '../utils/labels'

const route = useRoute()
const project = useProjectStore()
const board = ref({ todo: [], in_progress: [], testing: [], done: [] })
const type = ref('')
const iterationId = ref('')
const dragging = ref(null)
const open = ref(null)

async function load() {
  try {
    const res = await workItemApi.kanban(route.params.projectId, {
      type: type.value || undefined,
      iterationId: iterationId.value || undefined,
    })
    board.value = {
      todo: res.data.todo || [],
      in_progress: res.data.in_progress || [],
      testing: res.data.testing || [],
      done: res.data.done || [],
    }
  } catch (e) {
    toast(e.message || '加载失败')
  }
}

onMounted(load)

function onDrag(item) {
  dragging.value = item
}

async function onDrop(status) {
  const item = dragging.value
  dragging.value = null
  if (!item || item.status === status) return
  const from = item.status
  board.value[from] = board.value[from].filter((x) => x.id !== item.id)
  item.status = status
  board.value[status] = [item, ...(board.value[status] || [])]
  try {
    await workItemApi.patchStatus(item.id, status)
  } catch (e) {
    toast(e.message || '更新状态失败')
    load()
  }
}

function onClose(changed) {
  open.value = null
  if (changed) load()
}
</script>

<style scoped>
.board {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
  align-items: start;
  min-height: calc(100vh - 140px);
}
.col {
  background: #f0f1f3;
  border-radius: 8px;
  padding: 10px;
  min-height: 420px;
}
.col header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  padding: 0 4px;
}
.item {
  padding: 12px;
  margin-bottom: 8px;
  cursor: grab;
}
.item:hover {
  box-shadow: var(--shadow);
}
.item-top {
  display: flex;
  gap: 6px;
  margin-bottom: 8px;
}
.item h4 {
  font-size: 14px;
  font-weight: 500;
  line-height: 1.4;
}
.item-foot {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 10px;
}
@media (max-width: 1100px) {
  .board {
    grid-template-columns: 1fr 1fr;
  }
}
</style>
