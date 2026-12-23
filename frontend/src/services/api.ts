import axios from 'axios';
import type { HealthResponse, Relationship, TableSchema } from '../types/schema';
import type {
  AIQueryResponse,
  DashboardSummary,
  QueryHistoryItem,
  SettingsInfo,
  SQLExecuteResponse,
  ValidationResult,
} from '../types/analytics';

const baseURL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';

export const apiClient = axios.create({
  baseURL,
  timeout: 60000,
  headers: {
    'Content-Type': 'application/json',
  },
});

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

export async function askAI(question: string): Promise<AIQueryResponse> {
  const { data } = await apiClient.post<AIQueryResponse>('/api/ai/query', { question });
  return data;
}

export async function validateSQL(sql: string): Promise<ValidationResult> {
  const { data } = await apiClient.post<ValidationResult>('/api/sql/validate', { sql });
  return data;
}

export async function executeSQL(sql: string, question?: string): Promise<SQLExecuteResponse> {
  const { data } = await apiClient.post<SQLExecuteResponse>('/api/sql/execute', { sql, question });
  return data;
}

export async function fetchDashboardSummary(): Promise<DashboardSummary> {
  const { data } = await apiClient.get<DashboardSummary>('/api/dashboard/summary');
  return data;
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
}): Promise<SettingsInfo> {
  const { data } = await apiClient.put<SettingsInfo>('/api/settings', payload);
  return data;
}
