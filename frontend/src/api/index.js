import http from './http'

export const authApi = {
  login: (data) => http.post('/auth/login', data),
  register: (data) => http.post('/auth/register', data),
  me: () => http.get('/auth/me'),
  users: (q) => http.get('/users', { params: { q } }),
}

export const projectApi = {
  list: () => http.get('/projects'),
  create: (data) => http.post('/projects', data),
  get: (id) => http.get(`/projects/${id}`),
  update: (id, data) => http.put(`/projects/${id}`, data),
  remove: (id) => http.delete(`/projects/${id}`),
  members: (id) => http.get(`/projects/${id}/members`),
  addMember: (id, data) => http.post(`/projects/${id}/members`, data),
  removeMember: (id, userId) => http.delete(`/projects/${id}/members/${userId}`),
  dashboard: (id) => http.get(`/projects/${id}/dashboard`),
}

export const iterationApi = {
  list: (projectId) => http.get(`/projects/${projectId}/iterations`),
  create: (projectId, data) => http.post(`/projects/${projectId}/iterations`, data),
  update: (id, data) => http.put(`/iterations/${id}`, data),
  remove: (id) => http.delete(`/iterations/${id}`),
}

export const workItemApi = {
  list: (projectId, params) => http.get(`/projects/${projectId}/workitems`, { params }),
  kanban: (projectId, params) => http.get(`/projects/${projectId}/kanban`, { params }),
  create: (projectId, data) => http.post(`/projects/${projectId}/workitems`, data),
  get: (id) => http.get(`/workitems/${id}`),
  update: (id, data) => http.put(`/workitems/${id}`, data),
  patchStatus: (id, status) => http.patch(`/workitems/${id}/status`, { status }),
  remove: (id) => http.delete(`/workitems/${id}`),
  comments: (id) => http.get(`/workitems/${id}/comments`),
  addComment: (id, content) => http.post(`/workitems/${id}/comments`, { content }),
}
