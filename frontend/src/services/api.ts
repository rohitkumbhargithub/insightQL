import axios from 'axios';
import type { HealthResponse, Relationship, TableSchema } from '../types/schema';

const baseURL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';

export const apiClient = axios.create({
  baseURL,
  timeout: 15000,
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
