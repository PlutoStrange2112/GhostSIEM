import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Users as UsersIcon, UserX } from 'lucide-react'
import { apiJSON } from '../lib/api'
import { useToast } from '../components/Toast/ToastContext'
import { SkeletonTable } from '../components/Skeleton/Skeleton'
import { UserSummary, Paged } from '../types/index'
import styles from './TablePage.module.css'
import uStyles from './Users.module.css'

const ROLES = ['admin', 'analyst', 'viewer'] as const

export default function UsersPage() {
  const [offset, setOffset] = useState(0)
  const LIMIT = 50
  const qc = useQueryClient()
  const { toast } = useToast()

  const { data, isLoading, error } = useQuery({
    queryKey: ['users', offset],
    queryFn: () => apiJSON<Paged<UserSummary>>(`/api/v1/users?limit=${LIMIT}&offset=${offset}`),
  })

  const users = data?.items ?? []
  const total = data?.total ?? 0

  const changeRole = async (user: UserSummary, role: string) => {
    try {
      await apiJSON(`/api/v1/users/${user.id}/role`, { method: 'PATCH', json: { role } })
      toast(`Role updated to ${role}`, 'success')
      qc.invalidateQueries({ queryKey: ['users'] })
    } catch (err: unknown) {
      toast(err instanceof Error ? err.message : 'Update failed', 'error')
    }
  }

  const deactivate = async (user: UserSummary) => {
    if (!confirm(`Deactivate ${user.email}?`)) return
    try {
      await apiJSON(`/api/v1/users/${user.id}`, { method: 'DELETE' })
      toast('User deactivated', 'success')
      qc.invalidateQueries({ queryKey: ['users'] })
    } catch (err: unknown) {
      toast(err instanceof Error ? err.message : 'Deactivate failed', 'error')
    }
  }

  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <h1 className={styles.title}><UsersIcon size={20} />Users</h1>
        <span className={styles.count}>{total} total</span>
      </header>

      {error && <div className={uStyles.errorBanner}>Failed to load users</div>}

      <div className={styles.tableWrap}>
        {isLoading ? (
          <SkeletonTable rows={5} cols={6} />
        ) : (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Email</th><th>Name</th><th>Role</th>
                <th>Active</th><th>Last Login</th><th></th>
              </tr>
            </thead>
            <tbody>
              {users.length > 0 ? users.map(u => (
                <tr key={u.id} className={u.active ? '' : uStyles.inactive}>
                  <td className={styles.bold}>{u.email}</td>
                  <td>{u.first_name} {u.last_name}</td>
                  <td>
                    {u.role === 'owner' ? (
                      <span className={uStyles.ownerBadge}>owner</span>
                    ) : (
                      <select className={uStyles.roleSelect} value={u.role}
                        onChange={e => changeRole(u, e.target.value)}>
                        {ROLES.map(r => <option key={r} value={r}>{r}</option>)}
                      </select>
                    )}
                  </td>
                  <td>
                    <span className={u.active ? uStyles.activeDot : uStyles.inactiveDot}>
                      {u.active ? 'Active' : 'Inactive'}
                    </span>
                  </td>
                  <td className={styles.mono}>
                    {u.last_login_at ? new Date(u.last_login_at).toLocaleString() : '—'}
                  </td>
                  <td>
                    {u.active && u.role !== 'owner' && (
                      <button className={uStyles.deactivateBtn} onClick={() => deactivate(u)} title="Deactivate">
                        <UserX size={14} />
                      </button>
                    )}
                  </td>
                </tr>
              )) : (
                <tr><td colSpan={6} className={styles.empty}>No users found 👻</td></tr>
              )}
            </tbody>
          </table>
        )}
      </div>
      {total > LIMIT && (
        <div className={uStyles.pagination}>
          <button className={uStyles.pageBtn} disabled={offset === 0}
            onClick={() => setOffset(Math.max(0, offset - LIMIT))}>← Prev</button>
          <span className={uStyles.pageInfo}>{offset + 1}–{Math.min(offset + LIMIT, total)} of {total}</span>
          <button className={uStyles.pageBtn} disabled={offset + LIMIT >= total}
            onClick={() => setOffset(offset + LIMIT)}>Next →</button>
        </div>
      )}
    </div>
  )
}
