import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AuthProvider, useAuth } from './auth/AuthContext'
import { RequireAuth } from './components/RequireAuth'
import Landing from './pages/Landing'
import Login from './pages/Login'
import Signup from './pages/Signup'
import Profile from './pages/Profile'
import ChangePassword from './pages/ChangePassword'
import CoachDashboard from './pages/CoachDashboard'
import AgeGroups from './pages/AgeGroups'
import MemberDetail from './pages/MemberDetail'

function HomeRedirect() {
  const { isAuthenticated, isCoach } = useAuth()
  if (!isAuthenticated) return <Landing />
  return <Navigate to={isCoach ? '/coach' : '/profile'} replace />
}

export default function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/" element={<HomeRedirect />} />
          <Route path="/login" element={<Login />} />
          <Route path="/signup" element={<Signup />} />
          <Route element={<RequireAuth />}>
            <Route path="/profile" element={<Profile />} />
            <Route path="/change-password" element={<ChangePassword />} />
          </Route>
          <Route element={<RequireAuth role="coach" />}>
            <Route path="/coach" element={<CoachDashboard />} />
            <Route path="/coach/reports/age-groups" element={<AgeGroups />} />
            <Route path="/coach/members/:id" element={<MemberDetail />} />
          </Route>
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  )
}
