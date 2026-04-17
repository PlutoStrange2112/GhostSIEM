import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import { useAuth } from './hooks/useAuth'
import { ToastProvider } from './components/Toast/ToastContext'
import ToastContainer from './components/Toast/Toast'
import { ErrorBoundary } from './components/ErrorBoundary'
import Layout from './components/Layout/Layout'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import AlertsPage from './pages/Alerts'
import AgentsPage from './pages/Agents'
import PlaybooksPage from './pages/Playbooks'
import EventsPage from './pages/Events'
import RulesPage from './pages/Rules'
import UsersPage from './pages/Users'
import AuditLogPage from './pages/AuditLog'

function ProtectedRoute({ children }: { children: React.ReactNode }) {
  const { isAuthenticated, isLoading } = useAuth()
  if (isLoading) return <LoadingScreen />
  if (!isAuthenticated) return <Navigate to="/login" replace />
  return <>{children}</>
}

function LoadingScreen() {
  return (
    <div style={{
      display: 'flex', alignItems: 'center', justifyContent: 'center',
      height: '100vh', background: 'var(--gt-black)',
    }}>
      <GhostLogo animated />
    </div>
  )
}

function GhostLogo({ animated }: { animated?: boolean }) {
  return (
    <div style={{
      display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 12,
      animation: animated ? 'pulse 2s infinite' : undefined,
    }}>
      <svg width="48" height="48" viewBox="0 0 48 48" fill="none">
        <path d="M24 4C14 4 8 11 8 20v20l4-4 4 4 4-4 4 4 4-4 4 4 4-4 4 4V20C44 11 34 4 24 4z"
          fill="var(--gt-ghost)" opacity="0.9"/>
        <circle cx="18" cy="19" r="3" fill="var(--gt-black)"/>
        <circle cx="30" cy="19" r="3" fill="var(--gt-black)"/>
      </svg>
      <span style={{ color: 'var(--gt-ghost)', fontWeight: 700, letterSpacing: '0.15em', fontSize: 13 }}>
        GOSIEM
      </span>
    </div>
  )
}

export default function App() {
  return (
    <ErrorBoundary>
    <ToastProvider>
    <ToastContainer />
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="/" element={
          <ProtectedRoute>
            <Layout />
          </ProtectedRoute>
        }>
          <Route index element={<Navigate to="/dashboard" replace />} />
          <Route path="dashboard" element={<Dashboard />} />
          <Route path="alerts" element={<AlertsPage />} />
          <Route path="agents" element={<AgentsPage />} />
          <Route path="events" element={<EventsPage />} />
          <Route path="playbooks" element={<PlaybooksPage />} />
          <Route path="rules" element={<RulesPage />} />
          <Route path="users" element={<UsersPage />} />
          <Route path="audit" element={<AuditLogPage />} />
        </Route>
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Routes>
    </BrowserRouter>
    </ToastProvider>
    </ErrorBoundary>
  )
}
