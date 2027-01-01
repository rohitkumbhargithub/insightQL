import axios from 'axios';
import type { HealthResponse, Relationship, TableSchema } from '../types/schema';
import type {
  AgentStep,
  AIQueryResponse,
  AuthResponse,
  DashboardSummary,
  ExplainResult,
  PinnedChartLive,
  QueryHistoryItem,
  ReportRun,
  SavedDatabase,
  ScheduledReport,
  SemanticMetric,
  SettingsInfo,
  SQLExecuteResponse,
  User,
  ValidationResult,
} from '../types/analytics';

const baseURL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';
const TOKEN_KEY = 'insightql_auth_token';

export function getAuthToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function setAuthToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token);
}

export function clearAuthToken(): void {
  localStorage.removeItem(TOKEN_KEY);
}

export const apiClient = axios.create({
  baseURL,
  timeout: 60000,
  headers: {
    'Content-Type': 'application/json',
  },
});

apiClient.interceptors.request.use((config) => {
  const token = getAuthToken();
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// ============================================================
// Auth
// ============================================================

export async function loginUser(email: string, password: string): Promise<AuthResponse> {
  const { data } = await apiClient.post<AuthResponse>('/api/auth/login', { email, password });
  setAuthToken(data.token);
  return data;
}

export async function registerUser(name: string, email: string, password: string): Promise<AuthResponse> {
  const { data } = await apiClient.post<AuthResponse>('/api/auth/register', { name, email, password });
  setAuthToken(data.token);
  return data;
}

export async function loginDemoUser(): Promise<AuthResponse> {
  const { data } = await apiClient.post<AuthResponse>('/api/auth/demo');
  setAuthToken(data.token);
  return data;
}

export async function fetchCurrentUser(): Promise<User> {
  const { data } = await apiClient.get<{ user: User }>('/api/auth/me');
  return data.user;
}

// ============================================================
// Health & Schema
// ============================================================

export async function fetchHealth(): Promise<HealthResponse> {
  const { data } = await apiClient.get<HealthResponse>('/health');
  return data;
}

export async function fetchSchema(): Promise<TableSchema[]> {
  const { data } = await apiClient.get<{ tables: TableSchema[] }>('/api/schema');
  return data.tables;
}

export async function fetchRelationships(): Promise<Relationship[]> {
  const { data } = await apiClient.get<{ relationships: Relationship[] }>('/api/schema/relationships');
  return data.relationships;
}

export async function fetchSemanticMetrics(): Promise<SemanticMetric[]> {
  const { data } = await apiClient.get<{ metrics: SemanticMetric[] }>('/api/semantic-metrics');
  return data.metrics;
}

// ============================================================
// AI Query (Standard + Live SSE Streaming)
// ============================================================

export async function askAI(question: string): Promise<AIQueryResponse> {
  const { data } = await apiClient.post<AIQueryResponse>('/api/ai/query', { question });
  return data;
}

export async function askAIStream(
  question: string,
  callbacks: {
    onStep: (step: AgentStep) => void;
    onComplete: (resp: AIQueryResponse) => void;
    onError: (message: string) => void;
  },
  followUp?: { previous_question: string; previous_sql: string }
): Promise<void> {
  const token = getAuthToken();
  const res = await fetch(`${baseURL}/api/ai/query/stream`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify({
      question,
      ...(followUp ? followUp : {}),
    }),
  });

  if (!res.ok) {
    let errMsg = `Request failed (${res.status})`;
    try {
      const json = (await res.json()) as { error?: string };
      if (json.error) errMsg = json.error;
    } catch {
      // ignore non-JSON error
    }
    callbacks.onError(errMsg);
    return;
  }

  const reader = res.body?.getReader();
  if (!reader) {
    callbacks.onError('Streaming response body unavailable');
    return;
  }

  const decoder = new TextDecoder();
  let buffer = '';

  while (true) {
    const { done, value } = await reader.read();
    if (done) break;
    buffer += decoder.decode(value, { stream: true });

    const blocks = buffer.split('\n\n');
    buffer = blocks.pop() || '';

    for (const block of blocks) {
      let eventName = 'message';
      let dataLine = '';
      for (const line of block.split('\n')) {
        if (line.startsWith('event:')) {
          eventName = line.slice(6).trim();
        } else if (line.startsWith('data:')) {
          dataLine += line.slice(5).trim();
        }
      }
      if (!dataLine) continue;
      const parsed = JSON.parse(dataLine);
      if (eventName === 'step') {
        callbacks.onStep(parsed as AgentStep);
      } else if (eventName === 'complete') {
        callbacks.onComplete(parsed as AIQueryResponse);
      } else if (eventName === 'error') {
        callbacks.onError((parsed as { error?: string }).error || 'AI streaming error');
      }
    }
  }
}

// ============================================================
// SQL, Dashboard, Pinned Charts, History & Settings
// ============================================================

export async function validateSQL(sql: string): Promise<ValidationResult> {
  const { data } = await apiClient.post<ValidationResult>('/api/sql/validate', { sql });
  return data;
}

export async function executeSQL(sql: string, question?: string): Promise<SQLExecuteResponse> {
  const { data } = await apiClient.post<SQLExecuteResponse>('/api/sql/execute', { sql, question });
  return data;
}

export async function explainSQL(sql: string): Promise<ExplainResult> {
  const { data } = await apiClient.post<ExplainResult>('/api/sql/explain', { sql });
  return data;
}

export async function fetchDashboardSummary(): Promise<DashboardSummary> {
  const { data } = await apiClient.get<DashboardSummary>('/api/dashboard/summary');
  return data;
}

export async function fetchPinnedCharts(): Promise<PinnedChartLive[]> {
  const { data } = await apiClient.get<{ charts: PinnedChartLive[] }>('/api/dashboard/pinned-charts');
  return data.charts;
}

export async function pinChart(payload: {
  title: string;
  question: string;
  sql_query: string;
  chart_type: string;
}): Promise<void> {
  await apiClient.post('/api/dashboard/pinned-charts', payload);
}

export async function deletePinnedChart(id: number): Promise<void> {
  await apiClient.delete(`/api/dashboard/pinned-charts/${id}`);
}

export async function fetchQueryHistory(limit = 50): Promise<QueryHistoryItem[]> {
  const { data } = await apiClient.get<{ history: QueryHistoryItem[] }>('/api/query-history', {
    params: { limit },
  });
  return data.history;
}

export async function clearQueryHistory(): Promise<void> {
  await apiClient.delete('/api/query-history');
}

export async function fetchSettings(): Promise<SettingsInfo> {
  const { data } = await apiClient.get<SettingsInfo>('/api/settings');
  return data;
}

export async function updateSettings(payload: {
  ai_provider: string;
  ai_model: string;
  query_timeout_ms: number;
  max_query_rows: number;
  database_url?: string;
  gemini_api_key?: string;
  openai_api_key?: string;
}): Promise<SettingsInfo> {
  const { data } = await apiClient.put<SettingsInfo>('/api/settings', payload);
  return data;
}

export async function fetchDatabases(): Promise<SavedDatabase[]> {
  const { data } = await apiClient.get<{ databases: SavedDatabase[] }>('/api/databases');
  return data.databases;
}

export async function addDatabase(label: string, database_url: string): Promise<SavedDatabase[]> {
  const { data } = await apiClient.post<{ databases: SavedDatabase[] }>('/api/databases', {
    label,
    database_url,
    activate: true,
  });
  return data.databases;
}

export async function activateDatabase(id: number): Promise<SavedDatabase[]> {
  const { data } = await apiClient.post<{ databases: SavedDatabase[] }>(`/api/databases/${id}/activate`);
  return data.databases;
}

export async function deleteDatabase(id: number): Promise<SavedDatabase[]> {
  const { data } = await apiClient.delete<{ databases: SavedDatabase[] }>(`/api/databases/${id}`);
  return data.databases;
}

// ============================================================
// Admin User Roles & Scheduled Reports
// ============================================================

export async function fetchAdminUsers(): Promise<User[]> {
  const { data } = await apiClient.get<{ users: User[] }>('/api/admin/users');
  return data.users;
}

export async function updateUserRole(id: number, role: 'admin' | 'viewer'): Promise<User> {
  const { data } = await apiClient.put<{ user: User }>(`/api/admin/users/${id}/role`, { role });
  return data.user;
}

export async function fetchReports(): Promise<ScheduledReport[]> {
  const { data } = await apiClient.get<{ reports: ScheduledReport[] }>('/api/reports');
  return data.reports;
}

export async function createReport(payload: {
  title: string;
  sql_query: string;
  schedule_interval: '5m' | 'hourly' | 'daily';
  webhook_url?: string;
}): Promise<ScheduledReport> {
  const { data } = await apiClient.post<{ report: ScheduledReport }>('/api/reports', payload);
  return data.report;
}

export async function deleteReport(id: number): Promise<void> {
  await apiClient.delete(`/api/reports/${id}`);
}

export async function runReportNow(id: number): Promise<ReportRun> {
  const { data } = await apiClient.post<{ run: ReportRun }>(`/api/reports/${id}/run`);
  return data.run;
}

export async function fetchReportRuns(id: number): Promise<ReportRun[]> {
  const { data } = await apiClient.get<{ runs: ReportRun[] }>(`/api/reports/${id}/runs`);
  return data.runs;
}
