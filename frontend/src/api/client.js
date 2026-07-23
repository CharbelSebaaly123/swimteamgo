const API_BASE = import.meta.env.VITE_API_BASE || ''

export async function api(path, { method = 'GET', body, token, formData } = {}) {
  const headers = {}
  if (token) headers.Authorization = `Bearer ${token}`
  if (body && !formData) headers['Content-Type'] = 'application/json'

  const res = await fetch(`${API_BASE}${path}`, {
    method,
    headers,
    body: formData || (body ? JSON.stringify(body) : undefined),
  })

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error || 'Request failed')
  }
  if (res.status === 204) return null
  return res.json()
}

export const authApi = {
  login: (username, password) =>
    api('/api/auth/login', { method: 'POST', body: { username, password } }),
  signup: (username, password, email) =>
    api('/api/auth/signup', { method: 'POST', body: { username, password, email } }),
  changePassword: (token, current_password, new_password) =>
    api('/api/auth/change-password', {
      method: 'POST',
      token,
      body: { current_password, new_password },
    }),
}

export const profileApi = {
  get: (token) => api('/api/profile', { token }),
  update: (token, data) => api('/api/profile', { method: 'PUT', token, body: data }),
  uploadPicture: (token, file) => {
    const formData = new FormData()
    formData.append('picture', file)
    return api('/api/profile/picture', { method: 'POST', token, formData })
  },
}

/** Normalize picture upload responses (user + optional conversion stats). */
export function unwrapPictureResponse(data) {
  if (data?.user) return data
  return { user: data, conversion: null }
}

export const coachApi = {
  metrics: (token) => api('/api/coach/metrics', { token }),
  members: (token, sort = 'name') => api(`/api/coach/members?sort=${sort}`, { token }),
  member: (token, id) => api(`/api/coach/members/${id}`, { token }),
  ageGroups: (token) => api('/api/coach/reports/age-groups', { token }),
}
