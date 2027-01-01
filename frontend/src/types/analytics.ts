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

export interface AnomalyAlert {
  metric: string;
  period: string;
  severity: 'spike' | 'drop';
  change_pct: number;
  message: string;
}

export interface SemanticMetric {
  name: string;
  display_name: string;
  description: string;
  sql_formula: string;
  table: string;
  unit: string;
}

export interface DashboardSummary {
  is_demo_schema: boolean;
  database_name: string;
  table_count: number;
  estimated_rows: number;
  total_revenue: number;
  total_purchase_amount: number;
  total_orders: number;
  active_vendors: number;
  monthly_revenue: MonthlyRevenuePoint[];
  recent_queries: QueryHistoryItem[];
  anomalies: AnomalyAlert[];
}

export interface SettingsInfo {
  ai_provider: string;
  ai_model: string;
  query_timeout_ms: number;
  max_query_rows: number;
  database_name: string;
  masked_db_url?: string;
  has_gemini_key?: boolean;
  masked_gemini_key?: string;
  has_openai_key?: boolean;
  masked_openai_key?: string;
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

export interface SavedDatabase {
  id: number;
  label: string;
  database_name: string;
  masked_url: string;
  is_active: boolean;
  created_at: string;
}

export interface ScheduledReport {
  id: number;
  user_id: number;
  title: string;
  sql_query: string;
  schedule_interval: '5m' | 'hourly' | 'daily';
  webhook_url?: string;
  is_active: boolean;
  last_run_at?: string;
  next_run_at: string;
  created_at: string;
}

export interface ReportRun {
  id: number;
  report_id: number;
  status: string;
  row_count: number;
  execution_time_ms: number;
  sample_rows: Record<string, unknown>[];
  webhook_status?: string;
  error_message?: string;
  ran_at: string;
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
