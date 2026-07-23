import { createContext, useContext, useMemo, useState } from 'react'
import { authApi, profileApi } from '../api/client'

const AuthContext = createContext(null)
const STORAGE_KEY = 'swimteamgo_auth'

function loadStored() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : { token: null, user: null }
  } catch {
    return { token: null, user: null }
  }
}

export function AuthProvider({ children }) {
  const [session, setSession] = useState(loadStored)

  function persist(next) {
    setSession(next)
    if (next.token) localStorage.setItem(STORAGE_KEY, JSON.stringify(next))
    else localStorage.removeItem(STORAGE_KEY)
  }

  async function login(username, password) {
    const data = await authApi.login(username, password)
    persist({ token: data.token, user: data.user })
    return data.user
  }

  async function signup(username, password, email) {
    const data = await authApi.signup(username, password, email)
    persist({ token: data.token, user: data.user })
    return data.user
  }

  function logout() {
    persist({ token: null, user: null })
  }

  async function refreshProfile() {
    if (!session.token) return null
    const user = await profileApi.get(session.token)
    persist({ token: session.token, user })
    return user
  }

  function setUser(user) {
    persist({ token: session.token, user })
  }

  const value = useMemo(
    () => ({
      token: session.token,
      user: session.user,
      isAuthenticated: Boolean(session.token),
      isCoach: session.user?.role === 'coach',
      login,
      signup,
      logout,
      refreshProfile,
      setUser,
    }),
    [session],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
