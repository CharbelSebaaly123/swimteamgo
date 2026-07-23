import { useState } from 'react'
import AppShell from '../components/AppShell'
import { useAuth } from '../auth/AuthContext'
import { authApi } from '../api/client'

export default function ChangePassword() {
  const { token } = useAuth()
  const [currentPassword, setCurrent] = useState('')
  const [newPassword, setNew] = useState('')
  const [confirm, setConfirm] = useState('')
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [loading, setLoading] = useState(false)

  async function onSubmit(e) {
    e.preventDefault()
    setError('')
    setMessage('')
    if (newPassword !== confirm) {
      setError('New passwords do not match')
      return
    }
    setLoading(true)
    try {
      await authApi.changePassword(token, currentPassword, newPassword)
      setMessage('Password updated.')
      setCurrent('')
      setNew('')
      setConfirm('')
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <AppShell>
      <section className="page narrow">
        <header className="page-head">
          <h1>Change password</h1>
          <p className="muted">Available for both coach and member accounts.</p>
        </header>
        <form className="form-stack fade-in" onSubmit={onSubmit}>
          {error && <p className="error">{error}</p>}
          {message && <p className="success">{message}</p>}
          <label>
            Current password
            <input
              type="password"
              value={currentPassword}
              onChange={(e) => setCurrent(e.target.value)}
              required
            />
          </label>
          <label>
            New password
            <input
              type="password"
              value={newPassword}
              onChange={(e) => setNew(e.target.value)}
              minLength={8}
              required
            />
          </label>
          <label>
            Confirm new password
            <input type="password" value={confirm} onChange={(e) => setConfirm(e.target.value)} required />
          </label>
          <button className="btn btn-primary" type="submit" disabled={loading}>
            {loading ? 'Updating…' : 'Update password'}
          </button>
        </form>
      </section>
    </AppShell>
  )
}
