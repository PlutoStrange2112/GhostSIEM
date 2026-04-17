import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Monitor, Wifi, WifiOff, Trash2, KeyRound } from 'lucide-react'
import { apiJSON } from '../lib/api'
import { useToast } from '../components/Toast/ToastContext'
import { SkeletonTable } from '../components/Skeleton/Skeleton'
import { Agent } from '../types/index'
import styles from './TablePage.module.css'
import agStyles from './Agents.module.css'

export default function AgentsPage() {
  const [confirming, setConfirming] = useState<string | null>(null)
  const qc = useQueryClient()
  const { toast } = useToast()

  const { data, isLoading, error } = useQuery({
    queryKey: ['agents'],
    queryFn: () => apiJSON<Agent[]>('/api/v1/agents'),
    refetchInterval: 30_000,
  })
  const agents: Agent[] = Array.isArray(data) ? data : []

  const revokeToken = async (id: string, hostname: string) => {
    try {
      await apiJSON(`/api/v1/agents/${id}/revoke`, { method: 'POST' })
      toast(`Token revoked for ${hostname}`, 'success')
      qc.invalidateQueries({ queryKey: ['agents'] })
    } catch (err: unknown) {
      toast(err instanceof Error ? err.message : 'Revoke failed', 'error')
    }
  }

  const deleteAgent = async (id: string, hostname: string) => {
    try {
      await apiJSON(`/api/v1/agents/${id}`, { method: 'DELETE' })
      toast(`Agent ${hostname} deleted`, 'success')
      qc.invalidateQueries({ queryKey: ['agents'] })
    } catch (err: unknown) {
      toast(err instanceof Error ? err.message : 'Delete failed', 'error')
    } finally {
      setConfirming(null)
    }
  }

  const onlineCount = agents.filter(a => a.status === 'online').length

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <h1 className={styles.title}><Monitor size={20} />Agents</h1>
        <div className={agStyles.stats}>
          <span className={agStyles.online}>{onlineCount} online</span>
          <span className={styles.count}>/ {agents.length} total</span>
        </div>
      </header>

      {error && <div className={agStyles.errorBanner}>Failed to load agents</div>}

      <div className={styles.tableWrap}>
        {isLoading ? (
          <SkeletonTable rows={4} cols={7} />
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Status</th><th>Hostname</th><th>IP Address</th>
                <th>OS</th><th>Version</th><th>Last Seen</th><th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {agents.length > 0 ? agents.map(a => (
                <tr key={a.id}>
                  <td>
                    <span className={styles.statusDot}
                      style={{ '--color': a.status === 'online' ? 'var(--gt-online)' : 'var(--gt-offline)' } as React.CSSProperties}>
                      {a.status === 'online' ? <Wifi size={14} /> : <WifiOff size={14} />}
                      {a.status}
                    </span>
                  </td>
                  <td className={styles.bold}>{a.hostname}</td>
                  <td className={styles.mono}>{a.ip_address}</td>
                  <td>{a.os} {a.os_version}</td>
                  <td className={styles.mono}>{a.agent_version}</td>
                  <td>{a.last_seen_at ? new Date(a.last_seen_at).toLocaleString() : 'Never'}</td>
                  <td>
                    <div className={agStyles.actions}>
                      <button className={agStyles.revokeBtn}
                        onClick={() => revokeToken(a.id, a.hostname)}
                        title="Revoke auth token">
                        <KeyRound size={13} /> Revoke
                      </button>
                      {confirming === a.id ? (
                        <div className={agStyles.confirmRow}>
                          <span className={agStyles.confirmText}>Delete?</span>
                          <button className={agStyles.confirmYes}
                            onClick={() => deleteAgent(a.id, a.hostname)}>Yes</button>
                          <button className={agStyles.confirmNo}
                            onClick={() => setConfirming(null)}>No</button>
                        </div>
                      ) : (
                        <button className={agStyles.deleteBtn}
                          onClick={() => setConfirming(a.id)}
                          title="Delete agent">
                          <Trash2 size={13} />
                        </button>
                      )}
                    </div>
                  </td>
                </tr>
              )) : (
                <tr><td colSpan={7} className={styles.empty}>No agents registered — deploy your first Ghost agent 👻</td></tr>
              )}
            </tbody>
          </table>
        )}
      </div>
    </div>
  )
}
