function csrfToken(): string {
  return document.cookie.match(/gt_csrf=([^;]+)/)?.[1] ?? ''
}

interface FetchOptions extends RequestInit {
  json?: unknown
}

// Singleton refresh promise — prevents concurrent refresh calls on parallel 401s
let _refreshing: Promise<boolean> | null = null

async function tryRefresh(): Promise<boolean> {
  if (!_refreshing) {
    _refreshing = fetch('/api/v1/auth/refresh', {
      method: 'POST',
      credentials: 'include',
    })
      .then(r => r.ok)
      .catch(() => false)
      .finally(() => { _refreshing = null })
  }
  return _refreshing
}

function buildInit(_path: string, options: FetchOptions): RequestInit {
  const { json, headers: rawHeaders, ...rest } = options
  const headers: Record<string, string> = { ...(rawHeaders as Record<string, string>) }

  if (json !== undefined) headers['Content-Type'] = 'application/json'

  const method = (rest.method ?? 'GET').toUpperCase()
  if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(method)) {
    const csrf = csrfToken()
    if (csrf) headers['X-CSRF-Token'] = csrf
  }

  return {
    ...rest,
    headers,
    credentials: 'include',
    body: json !== undefined ? JSON.stringify(json) : rest.body,
  }
}

export async function apiFetch(path: string, options: FetchOptions = {}): Promise<Response> {
  const init = buildInit(path, options)
  let res = await fetch(path, init)

  // On 401, attempt a silent token refresh then retry once
  if (res.status === 401 && !path.includes('/api/v1/auth/')) {
    const refreshed = await tryRefresh()
    if (refreshed) {
      // Refresh may have rotated the CSRF cookie — re-read it
      const method = ((init.method as string) ?? 'GET').toUpperCase()
      if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(method)) {
        const csrf = csrfToken()
        if (csrf) (init.headers as Record<string, string>)['X-CSRF-Token'] = csrf
      }
      res = await fetch(path, init)
    }
  }

  if (res.status === 401) {
    window.location.href = '/login'
    throw new Error('Unauthorized')
  }
  return res
}

export async function apiJSON<T>(path: string, options: FetchOptions = {}): Promise<T> {
  const res = await apiFetch(path, options)
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Request failed' }))
    throw new Error(err.error ?? `Request failed (${res.status})`)
  }
  return res.json()
}
