import { useEffect, useState } from 'react'
import AppShell from '../components/AppShell'
import { useAuth } from '../auth/AuthContext'
import { profileApi } from '../api/client'

const empty = {
  full_name: '',
  nickname: '',
  email: '',
  phone: '',
  address: '',
  date_of_birth: '',
}

export default function Profile() {
  const { token, user, setUser } = useAuth()
  const [form, setForm] = useState(empty)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')
  const [loading, setLoading] = useState(false)
  const [uploading, setUploading] = useState(false)

  useEffect(() => {
    if (!user) return
    setForm({
      full_name: user.full_name || '',
      nickname: user.nickname || '',
      email: user.email || '',
      phone: user.phone || '',
      address: user.address || '',
      date_of_birth: user.date_of_birth || '',
    })
  }, [user])

  function setField(key, value) {
    setForm((f) => ({ ...f, [key]: value }))
  }

  async function onSave(e) {
    e.preventDefault()
    setError('')
    setMessage('')
    setLoading(true)
    try {
      const updated = await profileApi.update(token, form)
      setUser(updated)
      setMessage('Profile saved.')
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  async function onPicture(e) {
    const file = e.target.files?.[0]
    if (!file) return
    setError('')
    setMessage('')
    setUploading(true)
    try {
      const updated = await profileApi.uploadPicture(token, file)
      setUser(updated)
      setMessage('Picture uploaded and resized on the server.')
    } catch (err) {
      setError(err.message)
    } finally {
      setUploading(false)
      e.target.value = ''
    }
  }

  return (
    <AppShell>
      <section className="page">
        <header className="page-head">
          <h1>Your profile</h1>
          <p className="muted">
            Email and international phone are required. Address is optional. Date of birth is mandatory.
          </p>
          <p className={`flag ${user?.profile_complete ? 'ok' : 'warn'}`}>
            {user?.profile_complete ? 'Profile complete' : 'Profile incomplete'}
          </p>
        </header>

        <div className="profile-layout">
          <div className="avatar-panel">
            {user?.picture_url ? (
              <img src={user.picture_url} alt={user.full_name || user.username} className="avatar" />
            ) : (
              <div className="avatar placeholder">No photo</div>
            )}
            <label className="btn btn-secondary file-btn">
              {uploading ? 'Uploading…' : 'Upload picture'}
              <input type="file" accept="image/jpeg,image/png,image/webp" onChange={onPicture} hidden />
            </label>
            <p className="muted small">Images are resized to max 512px on upload.</p>
          </div>

          <form className="form-grid" onSubmit={onSave}>
            {error && <p className="error">{error}</p>}
            {message && <p className="success">{message}</p>}
            <label>
              Full name *
              <input value={form.full_name} onChange={(e) => setField('full_name', e.target.value)} required />
            </label>
            <label>
              Nickname
              <input value={form.nickname} onChange={(e) => setField('nickname', e.target.value)} />
            </label>
            <label>
              Email *
              <input type="email" value={form.email} onChange={(e) => setField('email', e.target.value)} required />
            </label>
            <label>
              Phone (international) *
              <input
                value={form.phone}
                onChange={(e) => setField('phone', e.target.value)}
                placeholder="+96171234567"
                required
              />
            </label>
            <label className="span-2">
              Address (optional)
              <input value={form.address} onChange={(e) => setField('address', e.target.value)} />
            </label>
            <label>
              Date of birth *
              <input
                type="date"
                value={form.date_of_birth}
                onChange={(e) => setField('date_of_birth', e.target.value)}
                required
              />
            </label>
            <div className="span-2">
              <button className="btn btn-primary" type="submit" disabled={loading}>
                {loading ? 'Saving…' : 'Save profile'}
              </button>
            </div>
          </form>
        </div>
      </section>
    </AppShell>
  )
}
