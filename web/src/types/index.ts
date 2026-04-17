export interface Paged<T> {
  items: T[]
  total: number
  limit: number
  offset: number
}

export type Severity = 'critical' | 'high' | 'medium' | 'low' | 'info'
export type AlertStatus = 'new' | 'in_progress' | 'resolved' | 'false_positive' | 'closed'
export type AgentStatus = 'online' | 'offline'
export type RunStatus = 'running' | 'success' | 'failed'

export interface User {
  id: string
  email: string
  first_name: string
  last_name: string
  role: string
}

export interface Alert {
  id: string
  tenant_id: string
  title: string
  description: string
  severity: Severity
  status: AlertStatus
  rule_id: string | null
  agent_id: string | null
  event_ids: string[] | null
  assignee_id: string | null
  closed_at: string | null
  created_at: string
  updated_at: string
}

export interface Agent {
  id: string
  tenant_id: string
  hostname: string
  ip_address: string
  os: string
  os_version: string
  agent_version: string
  status: AgentStatus
  last_seen_at: string | null
  created_at: string
}

export interface Event {
  id: string
  tenant_id: string
  agent_id: string
  source: string
  category: string
  severity: Severity
  timestamp: string
  received_at: string
  raw: string
  tags: string[]
}

export interface PlaybookStep {
  id: string
  action: string
  params: Record<string, unknown>
  timeout: number
  on_failure: string
}

export interface Playbook {
  id: string
  tenant_id: string
  name: string
  description: string
  enabled: boolean
  trigger: { type: string } | null
  steps: PlaybookStep[]
  created_at: string
  updated_at: string
}

export interface CorrelationRule {
  id: string
  tenant_id: string
  name: string
  description: string
  severity: Severity
  query: string
  window_secs: number
  threshold: number
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface UserSummary {
  id: string
  email: string
  first_name: string
  last_name: string
  role: string
  active: boolean
  last_login_at: string | null
  created_at: string
}

export interface AuditEntry {
  id: string
  tenant_id: string
  user_id: string
  action: string
  resource: string
  resource_id: string
  ip_address: string
  details: Record<string, unknown> | null
  created_at: string
}

export interface PlaybookRun {
  id: string
  playbook_id: string
  alert_id: string | null
  status: RunStatus
  error: string
  created_at: string
  finished_at: string | null
}
