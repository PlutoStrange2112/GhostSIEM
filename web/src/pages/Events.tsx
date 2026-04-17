import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Activity, Filter, ChevronDown, ChevronRight } from 'lucide-react'
import { apiJSON } from '../lib/api'
import { SkeletonTable } from '../components/Skeleton/Skeleton'
import { Event, Paged } from '../types/index'
import styles from './TablePage.module.css'
import eStyles from './Events.module.css'

const SOURCES   = ['', 'syslog', 'winlog', 'auditd', 'network', 'fileintegrity', 'process']
const SEVERITIES = ['', 'critical', 'high', 'medium', 'low', 'info'] as const

const LIMIT = 50

export default function EventsPage() {
  const [source,   setSource]   = useState('')
  const [severity, setSeverity] = useState('')
  const [from,     setFrom]     = useState('')
  const [to,       setTo]       = useState('')
  const [expanded, setExpanded] = useState<string | null>(null)
  const [offset,   setOffset]   = useState(0)

  const params = new URLSearchParams()
  if (source)   params.set('source', source)
  if (severity) params.set('severity', severity)
  if (from)     params.set('from', new Date(from).toISOString())
  if (to)       params.set('to',   new Date(to).toISOString())
  params.set('limit', String(LIMIT))
  params.set('offset', String(offset))

  const { data, isLoading, error } = useQuery({
    queryKey: ['events', source, severity, from, to, offset],
    queryFn: () => apiJSON<Paged<Event>>(`/api/v1/events?${params}`),
    refetchInterval: 15_000,
  })

  const events: Event[] = data?.items ?? []
  const total = data?.total ?? 0

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <h1 className={styles.title}><Activity size={20} />Events</h1>
        <span className={styles.count}>{total} total</span>
      </header>

      <div className={eStyles.filters}>
        <Filter size={14} color="var(--gt-text-ghost)" />
        <select value={source} onChange={e => setSource(e.target.value)} className={styles.select}>
          {SOURCES.map(s => <option key={s} value={s}>{s || 'All Sources'}</option>)}
        </select>
        <select value={severity} onChange={e => setSeverity(e.target.value)} className={styles.select}>
          {SEVERITIES.map(s => <option key={s} value={s}>{s || 'All Severities'}</option>)}
        </select>
        <input type="datetime-local" value={from} onChange={e => setFrom(e.target.value)}
          className={eStyles.dateInput} title="From" />
        <span className={eStyles.dateSep}>→</span>
        <input type="datetime-local" value={to} onChange={e => setTo(e.target.value)}
          className={eStyles.dateInput} title="To" />
        {(source || severity || from || to) && (
          <button className={eStyles.clearBtn}
            onClick={() => { setSource(''); setSeverity(''); setFrom(''); setTo(''); setOffset(0) }}>
            Clear
          </button>
        )}
      </div>

      {error && <div className={eStyles.errorBanner}>Failed to load events</div>}

      <div className={styles.tableWrap}>
        {isLoading ? (
          <SkeletonTable rows={8} cols={6} />
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th style={{ width: 28 }}></th>
                <th>Timestamp</th><th>Source</th><th>Category</th>
                <th>Severity</th><th>Agent</th>
              </tr>
            </thead>
            <tbody>
              {events.length > 0 ? events.map(e => (
                <>
                  <tr key={e.id}>
                    <td>
                      <button className={eStyles.expandBtn}
                        onClick={() => setExpanded(expanded === e.id ? null : e.id)}>
                        {expanded === e.id ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
                      </button>
                    </td>
                    <td>{new Date(e.timestamp).toLocaleString()}</td>
                    <td><span className={styles.mono}>{e.source}</span></td>
                    <td>{e.category}</td>
                    <td><span className={`badge badge-${e.severity}`}>{e.severity}</span></td>
                    <td className={styles.mono}>{e.agent_id?.slice(0, 8)}…</td>
                  </tr>
                  {expanded === e.id && (
                    <tr key={`${e.id}-raw`}>
                      <td colSpan={6} className={eStyles.rawCell}>
                        <pre className={eStyles.raw}>{e.raw || '(no raw data)'}</pre>
                      </td>
                    </tr>
                  )}
                </>
              )) : (
                <tr><td colSpan={6} className={styles.empty}>No events — agents will stream data here 👻</td></tr>
              )}
            </tbody>
          </table>
        )}
      </div>
      {total > LIMIT && (
        <div className={eStyles.pagination}>
          <button className={eStyles.pageBtn} disabled={offset === 0}
            onClick={() => setOffset(Math.max(0, offset - LIMIT))}>← Prev</button>
          <span className={eStyles.pageInfo}>{offset + 1}–{Math.min(offset + LIMIT, total)} of {total}</span>
          <button className={eStyles.pageBtn} disabled={offset + LIMIT >= total}
            onClick={() => setOffset(offset + LIMIT)}>Next →</button>
        </div>
      )}
    </div>
  )
}
