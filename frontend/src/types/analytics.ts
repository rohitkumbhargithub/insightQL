export interface ChartDataset {
  label: string;
  data: number[];
}

export interface ChartConfig {
  type: 'bar' | 'line' | 'doughnut' | 'none';
  title?: string;
  labels?: string[];
  datasets?: ChartDataset[];
}

export interface AgentStep {
  step: number;
  tool: string;
  status: 'success' | 'failed';
  summary: string;
}

export interface ValidationResult {
  valid: boolean;
  normalized_sql?: string;
  errors: string[];
  tables_used?: string[];
}

export interface AIQueryResponse {
  question: string;
  sql: string;
  validation_status: string;
  columns: string[];
  rows: Record<string, unknown>[];
  row_count: number;
  execution_time_ms: number;
  chart_config: ChartConfig;
  explanation: string;
  agent_trace: AgentStep[];
  validation_result?: ValidationResult;
  demo_fallback?: boolean;
}

export interface ExplainResult {
  sql: string;
  total_cost: number;
  plan_rows: number;
  node_types: string[];
  indexes_used: string[];
  raw_plan?: unknown;
}

export interface SQLExecuteResponse {
  sql: string;
  columns: string[];
  rows: Record<string, unknown>[];
  row_count: number;
  execution_time_ms: number;
  chart_config: ChartConfig;
}

export interface QueryHistoryItem {
  id: number;
  question: string;
  generated_sql: string;
  status: 'success' | 'blocked' | 'error';
  execution_time_ms: number;
  row_count: number;
  error_message?: string;
  created_at: string;
}

export interface MonthlyRevenuePoint {
  month: string;
  revenue: number;
}

export interface DashboardSummary {
  total_revenue: number;
  total_purchase_amount: number;
  total_orders: number;
  active_vendors: number;
  monthly_revenue: MonthlyRevenuePoint[];
  recent_queries: QueryHistoryItem[];
}

export interface SettingsInfo {
  ai_provider: string;
  ai_model: string;
  query_timeout_ms: number;
  max_query_rows: number;
  database_name: string;
}

export interface User {
  id: number;
  name: string;
  email: string;
  role: string;
  created_at: string;
}

export interface AuthResponse {
  user: User;
  token: string;
}

export interface PinnedChartLive {
  id: number;
  title: string;
  question: string;
  sql_query: string;
  chart_type: 'bar' | 'line' | 'doughnut';
  chart_config: ChartConfig;
  execution_time_ms: number;
  error?: string;
  created_at: string;
}
