import { Link, NavLink } from 'react-router-dom'
import { useAuth } from '../auth/AuthContext'

export default function AppShell({ children }) {
  const { user, isCoach, logout } = useAuth()

  return (
    <div className="shell">
      <header className="topbar">
        <Link to={isCoach ? '/coach' : '/profile'} className="brand-mark">
          SwimTeamGo
        </Link>
        <nav className="nav">
          <NavLink to="/profile">Profile</NavLink>
          <NavLink to="/change-password">Password</NavLink>
          {isCoach && (
            <>
              <NavLink to="/coach">Roster</NavLink>
              <NavLink to="/coach/reports/age-groups">Age groups</NavLink>
            </>
          )}
        </nav>
        <div className="user-chip">
          <span>
            {user?.full_name || user?.username}
            {user?.nickname ? ` “${user.nickname}”` : ''}
          </span>
          <button type="button" className="btn btn-ghost" onClick={logout}>
            Log out
          </button>
        </div>
      </header>
      <main className="main fade-in">{children}</main>
    </div>
  )
}
