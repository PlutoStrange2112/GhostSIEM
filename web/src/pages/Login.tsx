import { useState, FormEvent } from 'react'
import { Navigate } from 'react-router-dom'
import { Ghost, Eye, EyeOff, Shield, UserPlus, LogIn } from 'lucide-react'
import { useAuth } from '../hooks/useAuth'
import styles from './Login.module.css'

type Mode = 'login' | 'register'

export default function Login() {
  const { isAuthenticated, login } = useAuth()
  const [mode, setMode] = useState<Mode>('login')

  // Login fields
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [showPw, setShowPw] = useState(false)

  // Register-only fields
  const [orgName, setOrgName] = useState('')
  const [firstName, setFirstName] = useState('')
  const [lastName, setLastName] = useState('')
  const [confirmPw, setConfirmPw] = useState('')

  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const [loading, setLoading] = useState(false)

  if (isAuthenticated) return <Navigate to="/dashboard" replace />

  const switchMode = (m: Mode) => {
    setMode(m)
    setError('')
    setSuccess('')
  }

  const handleLogin = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      await login(email, password)
    } catch (err: any) {
      setError(err.message || 'Authentication failed')
    } finally {
      setLoading(false)
    }
  }

  const handleRegister = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    if (password !== confirmPw) {
      setError('Passwords do not match')
      return
    }
    setLoading(true)
    try {
      const res = await fetch('/api/v1/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          tenant_name: orgName,
          email,
          password,
          first_name: firstName,
          last_name: lastName,
        }),
      })
      const data = await res.json()
      if (!res.ok) throw new Error(data.error || 'Registration failed')
      setSuccess('Account created — sign in to continue.')
      switchMode('login')
    } catch (err: any) {
      setError(err.message || 'Registration failed')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className={styles.page}>
      <div className={styles.bg} aria-hidden="true">
        {[...Array(6)].map((_, i) => (
          <div key={i} className={styles.orb} style={{ '--i': i } as any} />
        ))}
      </div>

      <div className={styles.card}>
        <div className={styles.header}>
          <div className={styles.logoWrap}>
            <Ghost size={40} color="var(--gt-ghost)" strokeWidth={1.5} />
          </div>
          <h1 className={styles.title}>GOSIEM</h1>
          <p className={styles.subtitle}>GhostTech Security Intelligence Platform</p>
          <div className={styles.tagline}>
            <Shield size={12} />
            Hauntingly Reliable IT Solutions
          </div>
        </div>

        {mode === 'login' ? (
          <form onSubmit={handleLogin} className={styles.form} noValidate>
            {error   && <div className={styles.error}   role="alert">{error}</div>}
            {success && <div className={styles.success} role="status">{success}</div>}

            <div className={styles.field}>
              <label htmlFor="email" className={styles.label}>Email Address</label>
              <input id="email" type="email" autoComplete="email" required
                value={email} onChange={e => setEmail(e.target.value)}
                className={styles.input} placeholder="analyst@yourorg.com" disabled={loading} />
            </div>

            <div className={styles.field}>
              <label htmlFor="password" className={styles.label}>Password</label>
              <div className={styles.passwordWrap}>
                <input id="password" type={showPw ? 'text' : 'password'}
                  autoComplete="current-password" required
                  value={password} onChange={e => setPassword(e.target.value)}
                  className={styles.input} placeholder="••••••••••••" disabled={loading} />
                <button type="button" className={styles.eyeBtn}
                  onClick={() => setShowPw(s => !s)}
                  aria-label={showPw ? 'Hide password' : 'Show password'}>
                  {showPw ? <EyeOff size={16} /> : <Eye size={16} />}
                </button>
              </div>
            </div>

            <button type="submit" className={styles.btn}
              disabled={loading || !email || !password}>
              <LogIn size={15} />
              {loading ? 'Authenticating...' : 'Sign In'}
            </button>

            <p className={styles.toggleText}>
              No account?{' '}
              <button type="button" className={styles.toggleLink}
                onClick={() => switchMode('register')}>
                Create one
              </button>
            </p>
          </form>
        ) : (
          <form onSubmit={handleRegister} className={styles.form} noValidate>
            {error && <div className={styles.error} role="alert">{error}</div>}

            <div className={styles.field}>
              <label htmlFor="orgName" className={styles.label}>Organization Name</label>
              <input id="orgName" type="text" autoComplete="organization" required
                value={orgName} onChange={e => setOrgName(e.target.value)}
                className={styles.input} placeholder="Acme Security Corp" disabled={loading} />
            </div>

            <div className={styles.row}>
              <div className={styles.field}>
                <label htmlFor="firstName" className={styles.label}>First Name</label>
                <input id="firstName" type="text" autoComplete="given-name" required
                  value={firstName} onChange={e => setFirstName(e.target.value)}
                  className={styles.input} placeholder="Morgan" disabled={loading} />
              </div>
              <div className={styles.field}>
                <label htmlFor="lastName" className={styles.label}>Last Name</label>
                <input id="lastName" type="text" autoComplete="family-name" required
                  value={lastName} onChange={e => setLastName(e.target.value)}
                  className={styles.input} placeholder="Smith" disabled={loading} />
              </div>
            </div>

            <div className={styles.field}>
              <label htmlFor="regEmail" className={styles.label}>Email Address</label>
              <input id="regEmail" type="email" autoComplete="email" required
                value={email} onChange={e => setEmail(e.target.value)}
                className={styles.input} placeholder="you@yourorg.com" disabled={loading} />
            </div>

            <div className={styles.field}>
              <label htmlFor="regPassword" className={styles.label}>Password</label>
              <div className={styles.passwordWrap}>
                <input id="regPassword" type={showPw ? 'text' : 'password'}
                  autoComplete="new-password" required minLength={12}
                  value={password} onChange={e => setPassword(e.target.value)}
                  className={styles.input} placeholder="Min 12 characters" disabled={loading} />
                <button type="button" className={styles.eyeBtn}
                  onClick={() => setShowPw(s => !s)}
                  aria-label={showPw ? 'Hide password' : 'Show password'}>
                  {showPw ? <EyeOff size={16} /> : <Eye size={16} />}
                </button>
              </div>
            </div>

            <div className={styles.field}>
              <label htmlFor="confirmPw" className={styles.label}>Confirm Password</label>
              <input id="confirmPw" type="password" autoComplete="new-password" required
                value={confirmPw} onChange={e => setConfirmPw(e.target.value)}
                className={styles.input} placeholder="••••••••••••" disabled={loading} />
            </div>

            <button type="submit" className={styles.btn}
              disabled={loading || !orgName || !email || !password || !confirmPw || !firstName || !lastName}>
              <UserPlus size={15} />
              {loading ? 'Creating account...' : 'Create Account'}
            </button>

            <p className={styles.toggleText}>
              Already have an account?{' '}
              <button type="button" className={styles.toggleLink}
                onClick={() => switchMode('login')}>
                Sign in
              </button>
            </p>
          </form>
        )}

        <p className={styles.footer}>
          Secured with TLS 1.3 · Argon2id · Zero Trust
        </p>
      </div>
    </div>
  )
}
