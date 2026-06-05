const API_BASE = import.meta.env.VITE_API_URL || '';

export type User = { id: number; email: string; role: string };

function authHeaders(): HeadersInit {
  const token = localStorage.getItem('token');
  return token
    ? { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }
    : { 'Content-Type': 'application/json' };
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: { ...authHeaders(), ...options?.headers },
  });
  if (res.status === 401) {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    window.location.href = '/login';
    throw new Error('Unauthorized');
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error((data as { error?: string }).error || res.statusText);
  }
  return data as T;
}

export const api = {
  login: (email: string, password: string) =>
    request<{ token: string; user: User }>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),
  me: () => request<User>('/api/v1/auth/me'),
  dashboard: () => request<DashboardSummary>('/api/v1/dashboard'),
  events: (params: URLSearchParams) =>
    request<{ items: Event[] }>(`/api/v1/events?${params}`),
  event: (id: number) => request<Event>(`/api/v1/events/${id}`),
  incidents: (params: URLSearchParams) =>
    request<{ items: Incident[] }>(`/api/v1/incidents?${params}`),
  incident: (id: number) => request<Incident>(`/api/v1/incidents/${id}`),
  updateIncidentStatus: (id: number, status: string, comment = '') =>
    request<{ status: string }>(`/api/v1/incidents/${id}/status`, {
      method: 'PATCH',
      body: JSON.stringify({ status, comment }),
    }),
  incidentAudit: (id: number) =>
    request<{ items: AuditEntry[] }>(`/api/v1/incidents/${id}/audit`),
  rules: () => request<{ items: AnalysisRule[] }>('/api/v1/rules'),
  createRule: (body: unknown) =>
    request<{ id: number }>('/api/v1/rules', { method: 'POST', body: JSON.stringify(body) }),
  updateRule: (id: number, body: unknown) =>
    request<{ status: string }>(`/api/v1/rules/${id}`, {
      method: 'PUT',
      body: JSON.stringify(body),
    }),
  audit: () => request<{ items: AuditEntry[] }>('/api/v1/audit'),
};

export type Event = {
  id: number;
  source: string;
  event_type: string;
  severity: string;
  occurred_at: string;
  received_at: string;
  payload: Record<string, unknown>;
  status: string;
  processed_at?: string;
};

export type Incident = {
  id: number;
  event_id?: number;
  rule_id?: number;
  title: string;
  description?: string;
  severity: string;
  status: string;
  source?: string;
  created_at: string;
  updated_at: string;
};

export type AnalysisRule = {
  id: number;
  name: string;
  description?: string;
  event_type?: string;
  severity?: string;
  conditions: { field: string; operator: string; value: unknown }[];
  incident_severity: string;
  is_active: boolean;
};

export type AuditEntry = {
  id: number;
  user_email?: string;
  action: string;
  entity_type?: string;
  entity_id?: number;
  details: Record<string, unknown>;
  created_at: string;
};

export type DashboardSummary = {
  events_total: number;
  events_today: number;
  incidents_open: number;
  incidents_total: number;
  events_by_severity: Record<string, number>;
  incidents_by_status: Record<string, number>;
  recent_events: Event[];
  recent_incidents: Incident[];
};
