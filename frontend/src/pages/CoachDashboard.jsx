import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import AppShell from '../components/AppShell'
import { useAuth } from '../auth/AuthContext'
import { coachApi } from '../api/client'

export default function CoachDashboard() {
  const { token } = useAuth()
  const [sort, setSort] = useState('age')
  const [metrics, setMetrics] = useState(null)
  const [members, setMembers] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false
    async function load() {
      setLoading(true)
      setError('')
      try {
        const [m, list] = await Promise.all([
          coachApi.metrics(token),
          coachApi.members(token, sort),
        ])
        if (!cancelled) {
          setMetrics(m)
          setMembers(list.members || [])
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      } finally {
        if (!cancelled) setLoading(false)
      }
    }
    load()
    return () => {
      cancelled = true
    }
  }, [token, sort])

  return (
    <AppShell>
      <section className="page">
        <header className="page-head">
          <h1>Coach roster</h1>
          <p className="muted">See who finished their profile, sort by age, and open member details.</p>
        </header>

        {error && <p className="error">{error}</p>}

        {metrics && (
          <div className="metrics fade-in">
            <div>
              <span className="metric-label">Members</span>
              <strong>{metrics.total_members}</strong>
            </div>
            <div>
              <span className="metric-label">Complete</span>
              <strong>{metrics.profiles_complete}</strong>
            </div>
            <div>
              <span className="metric-label">Incomplete</span>
              <strong>{metrics.profiles_incomplete}</strong>
            </div>
            <div>
              <span className="metric-label">Completion</span>
              <strong>{Math.round((metrics.completion_rate || 0) * 100)}%</strong>
            </div>
          </div>
        )}

        <div className="toolbar">
          <label>
            Sort by
            <select value={sort} onChange={(e) => setSort(e.target.value)}>
              <option value="age">Age (youngest first)</option>
              <option value="name">Name</option>
            </select>
          </label>
          <Link className="btn btn-secondary" to="/coach/reports/age-groups">
            Age group report
          </Link>
        </div>

        {loading ? (
          <p className="muted">Loading roster…</p>
        ) : (
          <div className="table-wrap fade-in">
            <table>
              <thead>
                <tr>
                  <th>Member</th>
                  <th>Age</th>
                  <th>Email</th>
                  <th>Phone</th>
                  <th>Profile</th>
                </tr>
              </thead>
              <tbody>
                {members.map((m) => (
                  <tr key={m.id}>
                    <td>
                      <Link to={`/coach/members/${m.id}`} className="member-link">
                        {m.picture_url && <img src={m.picture_url} alt="" className="thumb" />}
                        <span>
                          {m.full_name || m.username}
                          {m.nickname ? ` “${m.nickname}”` : ''}
                        </span>
                      </Link>
                    </td>
                    <td>{m.age ?? '—'}</td>
                    <td>{m.email || '—'}</td>
                    <td>{m.phone || '—'}</td>
                    <td>
                      <span className={`flag ${m.profile_complete ? 'ok' : 'warn'}`}>
                        {m.profile_complete ? 'Complete' : 'Incomplete'}
                      </span>
                    </td>
                  </tr>
                ))}
                {members.length === 0 && (
                  <tr>
                    <td colSpan={5} className="muted">
                      No members yet.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </AppShell>
  )
}
