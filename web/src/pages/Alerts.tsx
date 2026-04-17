import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { ShieldAlert, Filter, ChevronDown, ChevronRight } from 'lucide-react'
import { apiJSON } from '../lib/api'
import { useToast } from '../components/Toast/ToastContext'
import { SkeletonTable } from '../components/Skeleton/Skeleton'
import { Alert, AlertStatus, Paged } from '../types/index'
import styles from './TablePage.module.css'
import aStyles from './Alerts.module.css'

const SEVERITIES = ['', 'critical', 'high', 'medium', 'low', 'info'] as const
const STATUSES: Array<'' | AlertStatus> = ['', 'new', 'in_progress', 'resolved', 'false_positive', 'closed']

export default function AlertsPage() {
  const [severity, setSeverity] = useState('')
  const [status, setStatus]     = useState('')
  const [expanded, setExpanded] = useState<string | null>(null)
  const [offset, setOffset]     = useState(0)
  const LIMIT = 50
  const qc = useQueryClient()
  const { toast } = useToast()

  const params = new URLSearchParams()
  if (severity) params.set('severity', severity)
  if (status)   params.set('status', status)
  params.set('limit', String(LIMIT))
  params.set('offset', String(offset))

  const { data, isLoading, error } = useQuery({
    queryKey: ['alerts', severity, status, offset],
    queryFn: () => apiJSON<Paged<Alert>>(`/api/v1/alerts?${params}`),
  })

  const alerts: Alert[] = data?.items ?? []
  const total = data?.total ?? 0

  const updateStatus = async (alertID: string, newStatus: AlertStatus) => {
    try {
      await apiJSON(`/api/v1/alerts/${alertID}/status`, {
        method: 'PATCH',
        json: { status: newStatus },
      })
      toast(`Status updated to ${newStatus.replace('_', ' ')}`, 'success')
      qc.invalidateQueries({ queryKey: ['alerts'] })
    } catch (err: unknown) {
      toast(err instanceof Error ? err.message : 'Update failed', 'error')
    }
  }

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <h1 className={styles.title}><ShieldAlert size={20} />Alerts</h1>
        <div className={styles.filters}>
          <Filter size={14} color="var(--gt-text-ghost)" />
          <select value={severity} onChange={e => { setSeverity(e.target.value); setOffset(0) }} className={styles.select}>
            {SEVERITIES.map(s => <option key={s} value={s}>{s || 'All Severities'}</option>)}
          </select>
          <select value={status} onChange={e => { setStatus(e.target.value); setOffset(0) }} className={styles.select}>
            {STATUSES.map(s => <option key={s} value={s}>{s ? s.replace('_', ' ') : 'All Statuses'}</option>)}
          </select>
        </div>
      </header>

      {error && <div className={aStyles.errorBanner}>Failed to load alerts</div>}

      <div className={styles.tableWrap}>
        {isLoading ? (
          <SkeletonTable rows={6} cols={7} />
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th style={{ width: 28 }}></th>
                <th>Title</th><th>Severity</th><th>Status</th>
                <th>Rule</th><th>Created</th><th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {alerts.length > 0 ? alerts.map(a => (
                <>
                  <tr key={a.id} className={expanded === a.id ? aStyles.expandedRow : ''}>
                    <td>
                      <button className={aStyles.expandBtn}
                        onClick={() => setExpanded(expanded === a.id ? null : a.id)}>
                        {expanded === a.id ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
                      </button>
                    </td>
                    <td className={styles.bold}>{a.title}</td>
                    <td><span className={`badge badge-${a.severity}`}>{a.severity}</span></td>
                    <td><span className={styles.status}>{a.status.replace('_', ' ')}</span></td>
                    <td className={styles.mono}>{a.rule_id ? a.rule_id.slice(0, 8) + '…' : '—'}</td>
                    <td>{new Date(a.created_at).toLocaleString()}</td>
                    <td>
                      <select
                        className={aStyles.statusSelect}
                        value={a.status}
                        onChange={e => updateStatus(a.id, e.target.value as AlertStatus)}
                      >
                        {STATUSES.filter(Boolean).map(s => (
                          <option key={s} value={s}>{s.replace('_', ' ')}</option>
                        ))}
                      </select>
                    </td>
                  </tr>
                  {expanded === a.id && (
                    <tr key={`${a.id}-detail`} className={aStyles.detailRow}>
                      <td colSpan={7}>
                        <div className={aStyles.detail}>
                          <div className={aStyles.detailGrid}>
                            <div>
                              <div className={aStyles.detailLabel}>Description</div>
                              <div className={aStyles.detailValue}>{a.description || '—'}</div>
                            </div>
                            <div>
                              <div className={aStyles.detailLabel}>Alert ID</div>
                              <div className={`${aStyles.detailValue} ${styles.mono}`}>{a.id}</div>
                            </div>
                            <div>
                              <div className={aStyles.detailLabel}>Agent ID</div>
                              <div className={`${aStyles.detailValue} ${styles.mono}`}>{a.agent_id || '—'}</div>
                            </div>
                            <div>
                              <div className={aStyles.detailLabel}>Rule ID</div>
                              <div className={`${aStyles.detailValue} ${styles.mono}`}>{a.rule_id || '—'}</div>
                            </div>
                            <div>
                              <div className={aStyles.detailLabel}>Assignee</div>
                              <div className={aStyles.detailValue}>{a.assignee_id || 'Unassigned'}</div>
                            </div>
                            <div>
                              <div className={aStyles.detailLabel}>Last Updated</div>
                              <div className={aStyles.detailValue}>{new Date(a.updated_at).toLocaleString()}</div>
                            </div>
                          </div>
                          {Array.isArray(a.event_ids) && a.event_ids.length > 0 && (
                            <div className={aStyles.eventIds}>
                              <div className={aStyles.detailLabel}>Related Events</div>
                              <div className={aStyles.tagList}>
                                {a.event_ids.map(id => (
                                  <span key={id} className={aStyles.tag}>{id.slice(0, 8)}…</span>
                                ))}
                              </div>
                            </div>
                          )}
                        </div>
                      </td>
                    </tr>
                  )}
                </>
              )) : (
                <tr><td colSpan={7} className={styles.empty}>No alerts found 👻</td></tr>
              )}
            </tbody>
          </table>
        )}
      </div>
      {total > LIMIT && (
        <div className={aStyles.pagination}>
          <button className={aStyles.pageBtn} disabled={offset === 0}
            onClick={() => setOffset(Math.max(0, offset - LIMIT))}>← Prev</button>
          <span className={aStyles.pageInfo}>{offset + 1}–{Math.min(offset + LIMIT, total)} of {total}</span>
          <button className={aStyles.pageBtn} disabled={offset + LIMIT >= total}
            onClick={() => setOffset(offset + LIMIT)}>Next →</button>
        </div>
      )}
    </div>
  )
}
