import { Link } from 'react-router-dom'

export default function Landing() {
  return (
    <div className="landing">
      <div className="landing-veil" />
      <div className="landing-content fade-in">
        <p className="eyebrow">Team profiles · coach insights</p>
        <h1 className="brand-hero">SwimTeamGo</h1>
        <p className="lede">
          Members keep one complete profile. Coaches see readiness, ages, and who still needs to finish.
        </p>
        <div className="cta-row">
          <Link className="btn btn-primary" to="/login">
            Log in
          </Link>
          <Link className="btn btn-secondary" to="/signup">
            Member sign up
          </Link>
        </div>
      </div>
    </div>
  )
}
