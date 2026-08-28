import { defineStore } from 'pinia'
import { iterationApi, projectApi } from '../api'

export const useProjectStore = defineStore('project', {
  state: () => ({
    list: [],
    current: null,
    members: [],
    iterations: [],
  }),
  actions: {
    async fetchList() {
      const res = await projectApi.list()
      this.list = res.data || []
    },
    async loadWorkspace(id) {
      const pid = Number(id)
      const [p, m, i] = await Promise.all([
        projectApi.get(pid),
        projectApi.members(pid),
        iterationApi.list(pid),
      ])
      this.current = p.data
      this.members = m.data || []
      this.iterations = i.data || []
    },
    async refreshIterations(id) {
      const res = await iterationApi.list(id)
      this.iterations = res.data || []
    },
    async refreshMembers(id) {
      const res = await projectApi.members(id)
      this.members = res.data || []
    },
  },
})
