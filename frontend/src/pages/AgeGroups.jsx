import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import AppShell from '../components/AppShell'
import { useAuth } from '../auth/AuthContext'
import { coachApi } from '../api/client'

export default function AgeGroups() {
  const { token } = useAuth()
  const [groups, setGroups] = useState([])
  const [error, setError] = useState('')

  useEffect(() => {
    coachApi
      .ageGroups(token)
      .then((data) => setGroups(data.groups || []))
      .catch((err) => setError(err.message))
  }, [token])

  return (
    <AppShell>
      <section className="page">
        <header className="page-head">
          <h1>Age group report</h1>
          <p className="muted">Members grouped by age for training planning.</p>
          <Link to="/coach" className="text-link">
            ← Back to roster
          </Link>
        </header>
        {error && <p className="error">{error}</p>}
        <div className="group-list">
          {groups.map((g) => (
            <section key={g.label} className="group-block fade-in">
              <h2>
                {g.label} <span className="muted">({g.count})</span>
              </h2>
              {g.members.length === 0 ? (
                <p className="muted">No members in this group.</p>
              ) : (
                <ul>
                  {g.members.map((m) => (
                    <li key={m.id}>
                      <Link to={`/coach/members/${m.id}`}>
                        {m.full_name || m.username} {m.age != null ? `(${m.age})` : ''}
                      </Link>
                      <span className={`flag ${m.profile_complete ? 'ok' : 'warn'}`}>
                        {m.profile_complete ? 'Complete' : 'Incomplete'}
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          ))}
        </div>
      </section>
    </AppShell>
  )
}
