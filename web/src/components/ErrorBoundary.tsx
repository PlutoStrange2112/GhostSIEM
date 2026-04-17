import { Component, ErrorInfo, ReactNode } from 'react'

interface Props { children: ReactNode }
interface State { error: Error | null }

export class ErrorBoundary extends Component<Props, State> {
  state: State = { error: null }

  static getDerivedStateFromError(error: Error): State {
    return { error }
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error('[ErrorBoundary]', error, info.componentStack)
  }

  render() {
    if (this.state.error) {
      return (
        <div style={{
          display: 'flex', flexDirection: 'column', alignItems: 'center',
          justifyContent: 'center', height: '60vh', gap: 16,
          color: 'var(--gt-error)', textAlign: 'center',
        }}>
          <svg width="48" height="48" viewBox="0 0 48 48" fill="none">
            <circle cx="24" cy="24" r="22" stroke="currentColor" strokeWidth="2" opacity="0.3" />
            <path d="M24 14v12M24 30v4" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" />
          </svg>
          <div style={{ fontWeight: 700, fontSize: 16 }}>Something went wrong</div>
          <pre style={{ fontSize: 12, opacity: 0.6, maxWidth: 480, whiteSpace: 'pre-wrap' }}>
            {this.state.error.message}
          </pre>
          <button
            onClick={() => this.setState({ error: null })}
            style={{
              padding: '8px 20px', cursor: 'pointer',
              background: 'var(--gt-surface-2)', border: '1px solid var(--gt-border)',
              borderRadius: 'var(--gt-radius-sm)', color: 'var(--gt-text)', fontSize: 13,
            }}
          >
            Try again
          </button>
        </div>
      )
    }
    return this.props.children
  }
}
