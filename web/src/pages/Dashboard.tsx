import { useMemo } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ShieldAlert, Monitor, Activity, TrendingUp, Ghost } from 'lucide-react'
import { AreaChart, Area, XAxis, YAxis, Tooltip, ResponsiveContainer, PieChart, Pie, Cell } from 'recharts'
import { apiJSON } from '../lib/api'
import { Alert, Agent, Event, Paged } from '../types/index'
import styles from './Dashboard.module.css'

const SEVERITY_COLORS: Record<string, string> = {
  critical: 'var(--gt-critical)',
  high: 'var(--gt-high)',
  medium: 'var(--gt-medium)',
  low: 'var(--gt-low)',
  info: 'var(--gt-info)',
}

// Stable reference — captured once at module load, so chart doesn't re-bucket on every render
const CHART_NOW = Date.now()

function StatCard({ icon: Icon, label, value, sub, color }: {
  icon: React.ElementType; label: string; value: string | number; sub?: string; color?: string
}) {
  return (
    <div className={styles.statCard}>
      <div className={styles.statIcon} style={{ color: color || 'var(--gt-ghost)' }}>
        <Icon size={22} />
      </div>
      <div>
        <div className={styles.statValue}>{value}</div>
        <div className={styles.statLabel}>{label}</div>
        {sub && <div className={styles.statSub}>{sub}</div>}
      </div>
    </div>
  )
}

export default function Dashboard() {
  const from24h = useMemo(() => new Date(CHART_NOW - 24 * 60 * 60 * 1000).toISOString(), [])

  const { data: alertsData } = useQuery({
    queryKey: ['alerts-dashboard'],
    queryFn: () => apiJSON<Paged<Alert>>('/api/v1/alerts?limit=200'),
  })
  const { data: agents } = useQuery({
    queryKey: ['agents'],
    queryFn: () => apiJSON<Agent[]>('/api/v1/agents'),
  })
  const { data: eventsData } = useQuery({
    queryKey: ['events-24h'],
    queryFn: () => apiJSON<Paged<Event>>(`/api/v1/events?from=${from24h}&limit=200`),
    refetchInterval: 60_000,
  })

  const alertList: Alert[] = alertsData?.items ?? []
  const agentList: Agent[] = Array.isArray(agents) ? agents : []
  const eventList: Event[] = eventsData?.items ?? []

  const onlineAgents    = agentList.filter(a => a.status === 'online').length
  const openAlerts      = alertList.filter(a => a.status === 'new' || a.status === 'in_progress').length
  const criticalAlerts  = alertList.filter(a => a.severity === 'critical').length

  const severityCounts = useMemo(() =>
    (['critical', 'high', 'medium', 'low', 'info'] as const)
      .map(s => ({ name: s, value: alertList.filter(a => a.severity === s).length }))
      .filter(d => d.value > 0),
    [alertList],
  )

  // 12 × 2-hour buckets covering the last 24 hours — real data, no Math.random()
  const chartData = useMemo(() => {
    return Array.from({ length: 12 }, (_, i) => {
      const start = CHART_NOW - (12 - i) * 2 * 60 * 60 * 1000
      const end   = start + 2 * 60 * 60 * 1000
      const label = `${new Date(start).getHours()}:00`
      return {
        time:   label,
        events: eventList.filter(e => { const t = +new Date(e.timestamp); return t >= start && t < end }).length,
        alerts: alertList.filter(a => { const t = +new Date(a.created_at); return t >= start && t < end }).length,
      }
    })
  }, [eventList, alertList])

  const recentAlerts = alertList.slice(0, 5)

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <div>
          <h1 className={styles.title}>
            <Ghost size={22} color="var(--gt-ghost)" strokeWidth={1.5} />
            Security Overview
          </h1>
          <p className={styles.subtitle}>Real-time threat intelligence — Hauntingly Reliable</p>
        </div>
      </header>

      <div className={styles.stats}>
        <StatCard icon={ShieldAlert} label="Open Alerts"      value={openAlerts}      color="var(--gt-high)" />
        <StatCard icon={ShieldAlert} label="Critical Alerts"  value={criticalAlerts}  color="var(--gt-critical)" />
        <StatCard icon={Monitor}     label="Online Agents"    value={`${onlineAgents}/${agentList.length}`} color="var(--gt-online)" />
        <StatCard icon={Activity}    label="Events (24h)"     value={eventList.length} />
      </div>

      <div className={styles.charts}>
        <div className={styles.card}>
          <div className={styles.cardTitle}>
            <TrendingUp size={16} />
            Event &amp; Alert Volume (24h)
          </div>
          <ResponsiveContainer width="100%" height={200}>
            <AreaChart data={chartData}>
              <defs>
                <linearGradient id="evGrad" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%"  stopColor="var(--gt-ghost)" stopOpacity={0.3} />
                  <stop offset="95%" stopColor="var(--gt-ghost)" stopOpacity={0} />
                </linearGradient>
              </defs>
              <XAxis dataKey="time" tick={{ fill: 'var(--gt-text-ghost)', fontSize: 11 }} axisLine={false} tickLine={false} />
              <YAxis tick={{ fill: 'var(--gt-text-ghost)', fontSize: 11 }} axisLine={false} tickLine={false} allowDecimals={false} />
              <Tooltip
                contentStyle={{ background: 'var(--gt-surface-2)', border: '1px solid var(--gt-border)', borderRadius: 8, color: 'var(--gt-text)' }}
              />
              <Area type="monotone" dataKey="events" stroke="var(--gt-ghost)"    strokeWidth={2} fill="url(#evGrad)" name="Events" />
              <Area type="monotone" dataKey="alerts" stroke="var(--gt-critical)" strokeWidth={2} fill="none"         name="Alerts" />
            </AreaChart>
          </ResponsiveContainer>
        </div>

        <div className={styles.card}>
          <div className={styles.cardTitle}>
            <ShieldAlert size={16} />
            Alert Severity Distribution
          </div>
          {severityCounts.length > 0 ? (
            <ResponsiveContainer width="100%" height={200}>
              <PieChart>
                <Pie data={severityCounts} dataKey="value" nameKey="name" cx="50%" cy="50%" outerRadius={80}
                  label={({ name, percent }) => `${name} ${(percent * 100).toFixed(0)}%`}>
                  {severityCounts.map(entry => (
                    <Cell key={entry.name} fill={SEVERITY_COLORS[entry.name] || 'var(--gt-info)'} />
                  ))}
                </Pie>
                <Tooltip contentStyle={{ background: 'var(--gt-surface-2)', border: '1px solid var(--gt-border)', borderRadius: 8, color: 'var(--gt-text)' }} />
              </PieChart>
            </ResponsiveContainer>
          ) : (
            <div className={styles.empty}>No alert data</div>
          )}
        </div>
      </div>

      <div className={styles.card}>
        <div className={styles.cardTitle}><ShieldAlert size={16} />Recent Alerts</div>
        {recentAlerts.length > 0 ? (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Title</th><th>Severity</th><th>Status</th><th>Created</th>
              </tr>
            </thead>
            <tbody>
              {recentAlerts.map(a => (
                <tr key={a.id}>
                  <td>{a.title}</td>
                  <td><span className={`badge badge-${a.severity}`}>{a.severity}</span></td>
                  <td><span className={styles.status}>{a.status.replace('_', ' ')}</span></td>
                  <td>{new Date(a.created_at).toLocaleString()}</td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <div className={styles.empty}>No recent alerts — your network is quiet 👻</div>
        )}
      </div>
    </div>
  )
}
