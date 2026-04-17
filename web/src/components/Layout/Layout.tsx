import { Outlet, NavLink } from 'react-router-dom'
import { LayoutDashboard, ShieldAlert, Monitor, BookOpen, Activity, LogOut, Ghost, Shield, Users, ClipboardList } from 'lucide-react'
import { useAuth } from '../../hooks/useAuth'
import styles from './Layout.module.css'

const navItems = [
  { to: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { to: '/alerts',    label: 'Alerts',    icon: ShieldAlert },
  { to: '/agents',    label: 'Agents',    icon: Monitor },
  { to: '/events',    label: 'Events',    icon: Activity },
  { to: '/rules',     label: 'Rules',     icon: Shield },
  { to: '/playbooks', label: 'Playbooks', icon: BookOpen },
  { to: '/users',     label: 'Users',     icon: Users },
  { to: '/audit',     label: 'Audit Log', icon: ClipboardList },
]

export default function Layout() {
  const { user, logout } = useAuth()

  return (
    <div className={styles.shell}>
      <nav className={styles.sidebar}>
        <div className={styles.logo}>
          <Ghost size={28} color="var(--gt-ghost)" strokeWidth={1.5} />
          <div>
            <div className={styles.logoTitle}>GOSIEM</div>
            <div className={styles.logoSub}>GhostTech Security</div>
          </div>
        </div>

        <ul className={styles.nav}>
          {navItems.map(({ to, label, icon: Icon }) => (
            <li key={to}>
              <NavLink to={to} className={({ isActive }) =>
                [styles.navLink, isActive ? styles.navLinkActive : ''].join(' ')
              }>
                <Icon size={18} />
                <span>{label}</span>
              </NavLink>
            </li>
          ))}
        </ul>

        <div className={styles.sidebarFooter}>
          {user && (
            <div className={styles.userInfo}>
              <div className={styles.userAvatar}>{user.email?.[0]?.toUpperCase() ?? '?'}</div>
              <div>
                <div className={styles.userName}>{user.email}</div>
                <div className={styles.userRole}>{user.role}</div>
              </div>
            </div>
          )}
          <button onClick={logout} className={styles.logoutBtn} title="Sign out">
            <LogOut size={16} />
          </button>
        </div>
      </nav>

      <main className={styles.main}>
        <Outlet />
      </main>
    </div>
  )
}
