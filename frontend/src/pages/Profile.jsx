import { useEffect, useState } from 'react'
import AppShell from '../components/AppShell'
import { useAuth } from '../auth/AuthContext'
import { profileApi, unwrapPictureResponse } from '../api/client'
import { formatBytes, prepareImageForUpload } from '../utils/imageConvert'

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
  const [localPreview, setLocalPreview] = useState(null)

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

  useEffect(() => {
    return () => {
      if (localPreview) URL.revokeObjectURL(localPreview)
    }
  }, [localPreview])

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
      // Browser converts first (any common image → reasonable JPEG), then server re-checks.
      const prepared = await prepareImageForUpload(file, { maxSide: 512, quality: 0.82 })
      if (localPreview) URL.revokeObjectURL(localPreview)
      setLocalPreview(URL.createObjectURL(prepared.file))

      const raw = await profileApi.uploadPicture(token, prepared.file)
      const { user: updated, conversion } = unwrapPictureResponse(raw)
      setUser(updated)

      const from = formatBytes(prepared.originalBytes)
      const to = formatBytes(conversion?.stored_bytes || prepared.convertedBytes)
      const dims = conversion
        ? `${conversion.width}×${conversion.height}`
        : `${prepared.width}×${prepared.height}`
      setMessage(`Picture converted to ${dims} JPEG (${from} → ${to}).`)
    } catch (err) {
      setError(err.message)
    } finally {
      setUploading(false)
      e.target.value = ''
    }
  }

  const pictureSrc = localPreview || user?.picture_url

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
            {pictureSrc ? (
              <img src={pictureSrc} alt={user.full_name || user.username} className="avatar" />
            ) : (
              <div className="avatar placeholder">No photo</div>
            )}
            <label className="btn btn-secondary file-btn">
              {uploading ? 'Converting…' : 'Upload picture'}
              <input type="file" accept="image/*" onChange={onPicture} hidden disabled={uploading} />
            </label>
            <p className="muted small">
              Any phone photo works. We convert it to a max 512px JPEG so uploads stay small and fast.
            </p>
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
