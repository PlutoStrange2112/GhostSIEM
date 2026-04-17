import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { BookOpen, Play, Plus, ChevronDown, ChevronRight, CheckCircle, XCircle, Clock } from 'lucide-react'
import { apiJSON } from '../lib/api'
import { useToast } from '../components/Toast/ToastContext'
import { SkeletonTable } from '../components/Skeleton/Skeleton'
import { Playbook, PlaybookRun, PlaybookStep, Paged } from '../types/index'
import styles from './TablePage.module.css'
import pStyles from './Playbooks.module.css'

const DEFAULT_STEPS: PlaybookStep[] = [
  { id: 'step1', action: 'notify:log', params: { message: 'Playbook triggered' }, timeout: 30, on_failure: 'stop' },
]

export default function PlaybooksPage() {
  const [expanded, setExpanded]     = useState<string | null>(null)
  const [showCreate, setShowCreate] = useState(false)
  const [running, setRunning]       = useState<Set<string>>(new Set())
  const qc = useQueryClient()
  const { toast } = useToast()

  const { data, isLoading, error } = useQuery({
    queryKey: ['playbooks'],
    queryFn: () => apiJSON<Paged<Playbook>>('/api/v1/playbooks'),
  })
  const playbooks: Playbook[] = data?.items ?? []

  const runPlaybook = async (id: string, name: string) => {
    setRunning(s => new Set(s).add(id))
    try {
      await apiJSON(`/api/v1/playbooks/${id}/run`, { method: 'POST' })
      toast(`"${name}" started`, 'success')
      qc.invalidateQueries({ queryKey: ['runs', id] })
    } catch (err: unknown) {
      toast(err instanceof Error ? err.message : 'Run failed', 'error')
    } finally {
      setRunning(s => { const n = new Set(s); n.delete(id); return n })
    }
  }

  const toggleRuns = (id: string) => setExpanded(expanded === id ? null : id)

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <h1 className={styles.title}><BookOpen size={20} />Playbooks</h1>
        <button className={pStyles.createBtn} onClick={() => setShowCreate(true)}>
          <Plus size={14} /> New Playbook
        </button>
      </header>

      {error && <div className={pStyles.errorBanner}>Failed to load playbooks</div>}

      <div className={styles.tableWrap}>
        {isLoading ? (
          <SkeletonTable rows={4} cols={6} />
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th style={{ width: 28 }}></th>
                <th>Name</th><th>Description</th><th>Enabled</th>
                <th>Steps</th><th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {playbooks.length > 0 ? playbooks.map(p => (
                <>
                  <tr key={p.id}>
                    <td>
                      <button className={pStyles.expandBtn} onClick={() => toggleRuns(p.id)}>
                        {expanded === p.id ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
                      </button>
                    </td>
                    <td className={styles.bold}>{p.name}</td>
                    <td className={pStyles.desc}>{p.description || '—'}</td>
                    <td>
                      {p.enabled
                        ? <CheckCircle size={16} color="var(--gt-online)" />
                        : <XCircle size={16} color="var(--gt-error)" />}
                    </td>
                    <td>{Array.isArray(p.steps) ? p.steps.length : 0}</td>
                    <td>
                      <button className={styles.runBtn}
                        onClick={() => runPlaybook(p.id, p.name)}
                        disabled={!p.enabled || running.has(p.id)}>
                        <Play size={13} />
                        {running.has(p.id) ? 'Running…' : 'Run'}
                      </button>
                    </td>
                  </tr>
                  {expanded === p.id && (
                    <tr key={`${p.id}-runs`}>
                      <td colSpan={6} className={pStyles.runsCell}>
                        <RunHistory playbookID={p.id} />
                      </td>
                    </tr>
                  )}
                </>
              )) : (
                <tr><td colSpan={6} className={styles.empty}>No playbooks — create your first SOAR playbook 👻</td></tr>
              )}
            </tbody>
          </table>
        )}
      </div>

      {showCreate && <CreatePlaybookModal onClose={() => setShowCreate(false)} onCreated={() => {
        qc.invalidateQueries({ queryKey: ['playbooks'] })
        setShowCreate(false)
      }} />}
    </div>
  )
}

function RunHistory({ playbookID }: { playbookID: string }) {
  const { data, isLoading } = useQuery({
    queryKey: ['runs', playbookID],
    queryFn: () => apiJSON<PlaybookRun[]>(`/api/v1/playbooks/${playbookID}/runs`),
  })
  const runs: PlaybookRun[] = Array.isArray(data) ? data : []

  const statusColor = (s: string) =>
    s === 'success' ? 'var(--gt-online)' : s === 'failed' ? 'var(--gt-critical)' : 'var(--gt-warn)'

  return (
    <div className={pStyles.runsPanel}>
      <div className={pStyles.runsTitle}>Run History</div>
      {isLoading && <div className={pStyles.runsEmpty}>Loading…</div>}
      {!isLoading && runs.length === 0 && (
        <div className={pStyles.runsEmpty}>No runs yet</div>
      )}
      {runs.map(r => (
        <div key={r.id} className={pStyles.runRow}>
          <span style={{ color: statusColor(r.status) }}>
            {r.status === 'running' ? <Clock size={13} /> : r.status === 'success' ? <CheckCircle size={13} /> : <XCircle size={13} />}
          </span>
          <span className={pStyles.runStatus} style={{ color: statusColor(r.status) }}>{r.status}</span>
          <span className={pStyles.runDate}>{new Date(r.created_at).toLocaleString()}</span>
          {r.error && <span className={pStyles.runError}>{r.error}</span>}
        </div>
      ))}
    </div>
  )
}

function CreatePlaybookModal({ onClose, onCreated }: { onClose: () => void; onCreated: () => void }) {
  const [name, setName]           = useState('')
  const [desc, setDesc]           = useState('')
  const [stepsRaw, setStepsRaw]   = useState(JSON.stringify(DEFAULT_STEPS, null, 2))
  const [loading, setLoading]     = useState(false)
  const [err, setErr]             = useState('')
  const { toast } = useToast()

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    setErr('')
    let steps: PlaybookStep[]
    try {
      steps = JSON.parse(stepsRaw) as PlaybookStep[]
    } catch {
      setErr('Steps must be valid JSON')
      return
    }
    setLoading(true)
    try {
      await apiJSON('/api/v1/playbooks', {
        method: 'POST',
        json: { name, description: desc, enabled: true, steps },
      })
      toast(`Playbook "${name}" created`, 'success')
      onCreated()
    } catch (e: unknown) {
      setErr(e instanceof Error ? e.message : 'Create failed')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className={pStyles.overlay} onClick={onClose}>
      <div className={pStyles.modal} onClick={e => e.stopPropagation()}>
        <div className={pStyles.modalHeader}>
          <span>New Playbook</span>
          <button className={pStyles.closeBtn} onClick={onClose}>✕</button>
        </div>
        <form onSubmit={submit} className={pStyles.form}>
          {err && <div className={pStyles.errorBanner}>{err}</div>}
          <div className={pStyles.field}>
            <label className={pStyles.label}>Name</label>
            <input className={pStyles.input} value={name} onChange={e => setName(e.target.value)}
              placeholder="Auto-Isolate Compromised Host" required disabled={loading} />
          </div>
          <div className={pStyles.field}>
            <label className={pStyles.label}>Description</label>
            <input className={pStyles.input} value={desc} onChange={e => setDesc(e.target.value)}
              placeholder="Optional description" disabled={loading} />
          </div>
          <div className={pStyles.field}>
            <label className={pStyles.label}>Steps (JSON)</label>
            <textarea className={pStyles.textarea} value={stepsRaw}
              onChange={e => setStepsRaw(e.target.value)}
              rows={10} spellCheck={false} disabled={loading} />
          </div>
          <div className={pStyles.modalFooter}>
            <button type="button" className={pStyles.cancelBtn} onClick={onClose} disabled={loading}>Cancel</button>
            <button type="submit" className={pStyles.submitBtn} disabled={loading || !name}>
              {loading ? 'Creating…' : 'Create Playbook'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
