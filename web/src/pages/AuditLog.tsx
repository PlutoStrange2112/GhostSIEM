import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ClipboardList, Filter } from 'lucide-react'
import { apiJSON } from '../lib/api'
import { SkeletonTable } from '../components/Skeleton/Skeleton'
import { AuditEntry, Paged } from '../types/index'
import styles from './TablePage.module.css'
import aStyles from './AuditLog.module.css'

const ACTIONS = ['', 'user.role_change', 'user.deactivate', 'rule.create', 'rule.update', 'rule.toggle', 'rule.delete', 'alert.status_change'] as const
const RESOURCES = ['', 'user', 'correlation_rule', 'alert'] as const
const LIMIT = 50

export default function AuditLogPage() {
  const [action, setAction]   = useState('')
  const [resource, setResource] = useState('')
  const [offset, setOffset]   = useState(0)

  const params = new URLSearchParams()
  if (action)   params.set('action', action)
  if (resource) params.set('resource', resource)
  params.set('limit', String(LIMIT))
  params.set('offset', String(offset))

  const { data, isLoading, error } = useQuery({
    queryKey: ['audit', action, resource, offset],
    queryFn: () => apiJSON<Paged<AuditEntry>>(`/api/v1/audit?${params}`),
  })

  const entries = data?.items ?? []
  const total = data?.total ?? 0

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <h1 className={styles.title}><ClipboardList size={20} />Audit Log</h1>
        <div className={styles.filters}>
          <Filter size={14} color="var(--gt-text-ghost)" />
          <select value={action} onChange={e => { setAction(e.target.value); setOffset(0) }} className={styles.select}>
            {ACTIONS.map(a => <option key={a} value={a}>{a || 'All Actions'}</option>)}
          </select>
          <select value={resource} onChange={e => { setResource(e.target.value); setOffset(0) }} className={styles.select}>
            {RESOURCES.map(r => <option key={r} value={r}>{r || 'All Resources'}</option>)}
          </select>
        </div>
      </header>

      {error && <div className={aStyles.errorBanner}>Failed to load audit log</div>}

      <div className={styles.tableWrap}>
        {isLoading ? (
          <SkeletonTable rows={8} cols={6} />
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Time</th><th>Action</th><th>Resource</th>
                <th>Resource ID</th><th>User</th><th>IP</th><th>Details</th>
              </tr>
            </thead>
            <tbody>
              {entries.length > 0 ? entries.map(e => (
                <tr key={e.id}>
                  <td className={styles.mono} style={{ whiteSpace: 'nowrap' }}>{new Date(e.created_at).toLocaleString()}</td>
                  <td><span className={aStyles.actionTag}>{e.action}</span></td>
                  <td className={styles.mono}>{e.resource}</td>
                  <td className={styles.mono}>{e.resource_id ? e.resource_id.slice(0, 8) + '…' : '—'}</td>
                  <td className={styles.mono}>{e.user_id.slice(0, 8)}…</td>
                  <td className={styles.mono}>{e.ip_address}</td>
                  <td className={aStyles.details}>
                    {e.details ? JSON.stringify(e.details) : '—'}
                  </td>
                </tr>
              )) : (
                <tr><td colSpan={7} className={styles.empty}>No audit entries yet 👻</td></tr>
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
