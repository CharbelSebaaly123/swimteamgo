import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import AppShell from '../components/AppShell'
import { useAuth } from '../auth/AuthContext'
import { coachApi } from '../api/client'

export default function MemberDetail() {
  const { id } = useParams()
  const { token } = useAuth()
  const [member, setMember] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    coachApi
      .member(token, id)
      .then(setMember)
      .catch((err) => setError(err.message))
  }, [token, id])

  return (
    <AppShell>
      <section className="page narrow">
        <Link to="/coach" className="text-link">
          ← Back to roster
        </Link>
        {error && <p className="error">{error}</p>}
        {member && (
          <article className="detail fade-in">
            {member.picture_url ? (
              <img src={member.picture_url} alt={member.full_name} className="avatar lg" />
            ) : (
              <div className="avatar lg placeholder">No photo</div>
            )}
            <h1>{member.full_name || member.username}</h1>
            {member.nickname && <p className="muted">Nickname: {member.nickname}</p>}
            <p className={`flag ${member.profile_complete ? 'ok' : 'warn'}`}>
              {member.profile_complete ? 'Profile complete' : 'Profile incomplete'}
            </p>
            <dl className="facts">
              <div>
                <dt>Age</dt>
                <dd>{member.age ?? '—'}</dd>
              </div>
              <div>
                <dt>Email</dt>
                <dd>{member.email || '—'}</dd>
              </div>
              <div>
                <dt>Phone</dt>
                <dd>{member.phone || '—'}</dd>
              </div>
              <div>
                <dt>Date of birth</dt>
                <dd>{member.date_of_birth || '—'}</dd>
              </div>
              <div>
                <dt>Address</dt>
                <dd>{member.address || '—'}</dd>
              </div>
            </dl>
          </article>
        )}
      </section>
    </AppShell>
  )
}
