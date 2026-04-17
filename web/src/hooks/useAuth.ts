import { useState, useEffect } from 'react'

interface AuthState {
  isAuthenticated: boolean
  isLoading: boolean
  user: { id: string; email: string; role: string } | null
}

export function useAuth(): AuthState & { login: (email: string, password: string) => Promise<void>; logout: () => Promise<void> } {
  const [state, setState] = useState<AuthState>({ isAuthenticated: false, isLoading: true, user: null })

  useEffect(() => {
    fetch('/api/v1/auth/me', { credentials: 'include' })
      .then(r => r.ok ? r.json() : Promise.reject())
      .then(data => setState({ isAuthenticated: true, isLoading: false, user: { id: data.id, email: data.email, role: data.role } }))
      .catch(() => setState({ isAuthenticated: false, isLoading: false, user: null }))
  }, [])

  const login = async (email: string, password: string) => {
    // Get CSRF token from cookie
    const csrf = getCookie('gt_csrf')
    const res = await fetch('/api/v1/auth/login', {
      method: 'POST',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...(csrf ? { 'X-CSRF-Token': csrf } : {}),
      },
      body: JSON.stringify({ email, password }),
    })
    if (!res.ok) {
      const err = await res.json()
      throw new Error(err.error || 'Login failed')
    }
    const data = await res.json()
    setState({ isAuthenticated: true, isLoading: false, user: data.user })
  }

  const logout = async () => {
    const csrf = getCookie('gt_csrf')
    await fetch('/api/v1/auth/logout', {
      method: 'POST',
      credentials: 'include',
      headers: { ...(csrf ? { 'X-CSRF-Token': csrf } : {}) },
    })
    setState({ isAuthenticated: false, isLoading: false, user: null })
    window.location.href = '/login'
  }

  return { ...state, login, logout }
}

function getCookie(name: string): string | null {
  const match = document.cookie.match(new RegExp('(^|;)\\s*' + name + '=([^;]+)'))
  return match ? decodeURIComponent(match[2]) : null
}
