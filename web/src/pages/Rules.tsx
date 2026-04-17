import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Shield, Plus, ToggleLeft, ToggleRight, Trash2, Pencil } from 'lucide-react'
import { apiJSON } from '../lib/api'
import { useToast } from '../components/Toast/ToastContext'
import { SkeletonTable } from '../components/Skeleton/Skeleton'
import { CorrelationRule, Paged } from '../types/index'
import styles from './TablePage.module.css'
import rStyles from './Rules.module.css'

const SEVERITIES = ['critical', 'high', 'medium', 'low', 'info'] as const
const EMPTY_FORM = { name: '', description: '', severity: 'high' as string, query: '', window_secs: 300, threshold: 1, enabled: true }

export default function RulesPage() {
  const [offset, setOffset] = useState(0)
  const [showForm, setShowForm] = useState(false)
  const [editing, setEditing] = useState<CorrelationRule | null>(null)
  const [form, setForm] = useState(EMPTY_FORM)
  const LIMIT = 50
  const qc = useQueryClient()
  const { toast } = useToast()

  const { data, isLoading, error } = useQuery({
    queryKey: ['rules', offset],
    queryFn: () => apiJSON<Paged<CorrelationRule>>(`/api/v1/rules?limit=${LIMIT}&offset=${offset}`),
  })

  const rules = data?.items ?? []
  const total = data?.total ?? 0

  const openCreate = () => { setEditing(null); setForm(EMPTY_FORM); setShowForm(true) }
  const openEdit = (r: CorrelationRule) => {
    setEditing(r)
    setForm({ name: r.name, description: r.description, severity: r.severity, query: r.query, window_secs: r.window_secs, threshold: r.threshold, enabled: r.enabled })
    setShowForm(true)
  }

  const save = async () => {
    try {
      if (editing) {
        await apiJSON(`/api/v1/rules/${editing.id}`, { method: 'PUT', json: form })
        toast('Rule updated', 'success')
      } else {
        await apiJSON('/api/v1/rules', { method: 'POST', json: form })
        toast('Rule created', 'success')
      }
      setShowForm(false)
      qc.invalidateQueries({ queryKey: ['rules'] })
    } catch (err: unknown) {
      toast(err instanceof Error ? err.message : 'Save failed', 'error')
    }
  }

  const toggle = async (r: CorrelationRule) => {
    try {
      await apiJSON(`/api/v1/rules/${r.id}/toggle`, { method: 'POST' })
      qc.invalidateQueries({ queryKey: ['rules'] })
    } catch (err: unknown) {
      toast(err instanceof Error ? err.message : 'Toggle failed', 'error')
    }
  }

  const remove = async (r: CorrelationRule) => {
    if (!confirm(`Delete rule "${r.name}"?`)) return
    try {
      await apiJSON(`/api/v1/rules/${r.id}`, { method: 'DELETE' })
      toast('Rule deleted', 'success')
      qc.invalidateQueries({ queryKey: ['rules'] })
    } catch (err: unknown) {
      toast(err instanceof Error ? err.message : 'Delete failed', 'error')
    }
  }

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <h1 className={styles.title}><Shield size={20} />Correlation Rules</h1>
        <button className={rStyles.addBtn} onClick={openCreate}><Plus size={14} />New Rule</button>
      </header>

      {error && <div className={rStyles.errorBanner}>Failed to load rules</div>}

      {showForm && (
        <div className={rStyles.formCard}>
          <div className={rStyles.formTitle}>{editing ? 'Edit Rule' : 'New Rule'}</div>
          <div className={rStyles.formGrid}>
            <label className={rStyles.field}>
              <span>Name</span>
              <input className={rStyles.input} value={form.name}
                onChange={e => setForm(f => ({ ...f, name: e.target.value }))} />
            </label>
            <label className={rStyles.field}>
              <span>Severity</span>
              <select className={rStyles.input} value={form.severity}
                onChange={e => setForm(f => ({ ...f, severity: e.target.value }))}>
                {SEVERITIES.map(s => <option key={s} value={s}>{s}</option>)}
              </select>
            </label>
            <label className={rStyles.field} style={{ gridColumn: '1 / -1' }}>
              <span>Query</span>
              <input className={rStyles.input} value={form.query}
                placeholder='e.g. severity:critical OR category:malware'
                onChange={e => setForm(f => ({ ...f, query: e.target.value }))} />
            </label>
            <label className={rStyles.field} style={{ gridColumn: '1 / -1' }}>
              <span>Description</span>
              <input className={rStyles.input} value={form.description}
                onChange={e => setForm(f => ({ ...f, description: e.target.value }))} />
            </label>
            <label className={rStyles.field}>
              <span>Window (seconds)</span>
              <input type="number" className={rStyles.input} value={form.window_secs}
                onChange={e => setForm(f => ({ ...f, window_secs: parseInt(e.target.value) || 300 }))} />
            </label>
            <label className={rStyles.field}>
              <span>Threshold</span>
              <input type="number" className={rStyles.input} value={form.threshold}
                onChange={e => setForm(f => ({ ...f, threshold: parseInt(e.target.value) || 1 }))} />
            </label>
          </div>
          <div className={rStyles.formActions}>
            <button className={rStyles.cancelBtn} onClick={() => setShowForm(false)}>Cancel</button>
            <button className={rStyles.saveBtn} onClick={save}>{editing ? 'Update' : 'Create'}</button>
          </div>
        </div>
      )}

      <div className={styles.tableWrap}>
        {isLoading ? (
          <SkeletonTable rows={5} cols={6} />
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Name</th><th>Severity</th><th>Query</th>
                <th>Window</th><th>Threshold</th><th>Enabled</th><th></th>
              </tr>
            </thead>
            <tbody>
              {rules.length > 0 ? rules.map(r => (
                <tr key={r.id}>
                  <td className={styles.bold}>{r.name}</td>
                  <td><span className={`badge badge-${r.severity}`}>{r.severity}</span></td>
                  <td className={styles.mono} style={{ maxWidth: 260, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{r.query}</td>
                  <td>{r.window_secs}s</td>
                  <td>{r.threshold}</td>
                  <td>
                    <button className={rStyles.toggleBtn} onClick={() => toggle(r)} title={r.enabled ? 'Disable' : 'Enable'}>
                      {r.enabled ? <ToggleRight size={20} color="var(--gt-ghost)" /> : <ToggleLeft size={20} color="var(--gt-text-ghost)" />}
                    </button>
                  </td>
                  <td>
                    <div className={rStyles.actions}>
                      <button className={rStyles.iconBtn} onClick={() => openEdit(r)} title="Edit"><Pencil size={14} /></button>
                      <button className={rStyles.iconBtn} onClick={() => remove(r)} title="Delete"><Trash2 size={14} /></button>
                    </div>
                  </td>
                </tr>
              )) : (
                <tr><td colSpan={7} className={styles.empty}>No rules yet — create one to start correlating events 👻</td></tr>
              )}
            </tbody>
          </table>
        )}
      </div>
      {total > LIMIT && (
        <div className={rStyles.pagination}>
          <button className={rStyles.pageBtn} disabled={offset === 0}
            onClick={() => setOffset(Math.max(0, offset - LIMIT))}>← Prev</button>
          <span className={rStyles.pageInfo}>{offset + 1}–{Math.min(offset + LIMIT, total)} of {total}</span>
          <button className={rStyles.pageBtn} disabled={offset + LIMIT >= total}
            onClick={() => setOffset(offset + LIMIT)}>Next →</button>
        </div>
      )}
    </div>
  )
}
