<template>
  <div>
    <div class="page-head">
      <h2>成员</h2>
      <button class="btn" @click="show = true">添加成员</button>
    </div>
    <div class="card">
      <table class="table">
        <thead>
          <tr>
            <th>成员</th>
            <th>用户名</th>
            <th>角色</th>
            <th>加入时间</th>
            <th style="width: 100px">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="m in project.members" :key="m.id">
            <td>
              <span class="user-chip">
                <span class="avatar avatar-sm">{{ initial(m.user?.nickname) }}</span>
                {{ m.user?.nickname }}
              </span>
            </td>
            <td class="muted">{{ m.user?.username }}</td>
            <td><span class="tag tag-task">{{ ROLE_LABEL[m.role] }}</span></td>
            <td class="muted">{{ formatTime(m.createdAt) }}</td>
            <td>
              <button v-if="m.role !== 'owner'" class="btn btn-ghost btn-sm" @click="remove(m)">移除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="show" class="overlay" @click.self="show = false"></div>
    <div v-if="show" class="modal">
      <div class="modal-head">添加成员</div>
      <div class="modal-body">
        <div class="field">
          <label class="label">用户名</label>
          <input v-model="form.username" class="input" placeholder="已注册用户的用户名" />
        </div>
        <div class="field">
          <label class="label">角色</label>
          <select v-model="form.role" class="select">
            <option value="member">成员</option>
            <option value="admin">管理员</option>
          </select>
        </div>
      </div>
      <div class="modal-foot">
        <button class="btn btn-ghost" @click="show = false">取消</button>
        <button class="btn" @click="add">添加</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { projectApi } from '../api'
import { useProjectStore } from '../stores/project'
import { ROLE_LABEL, formatTime, initial, toast } from '../utils/labels'

const route = useRoute()
const project = useProjectStore()
const show = ref(false)
const form = reactive({ username: '', role: 'member' })

onMounted(() => project.refreshMembers(route.params.projectId))

async function add() {
  if (!form.username.trim()) {
    toast('请填写用户名')
    return
  }
  try {
    await projectApi.addMember(route.params.projectId, form)
    show.value = false
    form.username = ''
    form.role = 'member'
    await project.refreshMembers(route.params.projectId)
  } catch (e) {
    toast(e.message || '添加失败')
  }
}

async function remove(m) {
  if (!confirm(`将 ${m.user?.nickname} 移出项目？`)) return
  try {
    await projectApi.removeMember(route.params.projectId, m.userId)
    await project.refreshMembers(route.params.projectId)
  } catch (e) {
    toast(e.message || '移除失败')
  }
}
</script>
