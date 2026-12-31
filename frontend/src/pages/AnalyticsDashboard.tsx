import { createEffect, createSignal, For, on, Show } from 'solid-js';
import AutoChart from '../charts/AutoChart';
import { deletePinnedChart, fetchDashboardSummary, fetchPinnedCharts } from '../services/api';
import type { ChartConfig, DashboardSummary, PinnedChartLive } from '../types/analytics';

interface AnalyticsDashboardProps {
  onAskQuestion: (question: string) => void;
  dbVersion?: number;
}

export default function AnalyticsDashboard(props: AnalyticsDashboardProps) {
  const [summary, setSummary] = createSignal<DashboardSummary | null>(null);
  const [pinnedCharts, setPinnedCharts] = createSignal<PinnedChartLive[]>([]);
  const [quickQuestion, setQuickQuestion] = createSignal('');
  const [loading, setLoading] = createSignal(true);
  const [error, setError] = createSignal<string | null>(null);

  const loadSummary = async () => {
    setLoading(true);
    setError(null);
    try {
      const [data, pinned] = await Promise.all([fetchDashboardSummary(), fetchPinnedCharts()]);
      setSummary(data);
      setPinnedCharts(pinned);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load dashboard metrics');
    } finally {
      setLoading(false);
    }
  };

  const handleUnpin = async (id: number) => {
    try {
      await deletePinnedChart(id);
      setPinnedCharts((prev) => prev.filter((c) => c.id !== id));
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to unpin chart');
    }
  };

  createEffect(
    on(
      () => props.dbVersion,
      () => {
        void loadSummary();
      }
    )
  );

  const revenueChartConfig = (): ChartConfig => {
    const s = summary();
    if (!s || !s.monthly_revenue.length) {
      return { type: 'none' };
    }
    return {
      type: 'line',
      title: 'Monthly Sales Revenue (Last 6 Months)',
      labels: s.monthly_revenue.map((m) => m.month),
      datasets: [
        {
          label: 'Revenue ($)',
          data: s.monthly_revenue.map((m) => m.revenue),
        },
      ],
    };
  };

  const formatCurrency = (val: number) =>
    new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD', maximumFractionDigits: 0 }).format(val);

  const handleSubmit = (e: Event) => {
    e.preventDefault();
    const q = quickQuestion().trim();
    if (q) {
      props.onAskQuestion(q);
    }
  };

  return (
    <div class="space-y-6">
      <header class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 class="text-2xl font-bold text-slate-900">Analytics Dashboard</h2>
          <p class="text-sm text-slate-500 mt-1">
            Real-time business overview from{' '}
            <code class="px-1.5 py-0.5 rounded bg-slate-100 text-indigo-700">
              {summary()?.database_name || 'insightql_demo'}
            </code>
          </p>
        </div>
        <button
          type="button"
          onClick={() => void loadSummary()}
          class="px-4 py-2 rounded-lg border border-slate-200 bg-white hover:bg-slate-50 text-sm font-medium text-slate-700 transition cursor-pointer"
        >
          Refresh Metrics
        </button>
      </header>

      {/* Quick Natural Language Input */}
      <form onSubmit={handleSubmit} class="bg-white rounded-xl border border-slate-200 p-4 shadow-xs flex flex-col sm:flex-row gap-3">
        <input
          type="text"
          value={quickQuestion()}
          onInput={(e) => setQuickQuestion(e.currentTarget.value)}
          placeholder="Ask a business question in plain English (e.g., Show the top 5 vendors by purchase amount)..."
          class="flex-1 px-4 py-2.5 rounded-lg border border-slate-200 focus:outline-none focus:ring-2 focus:ring-indigo-500 text-sm"
        />
        <button
          type="submit"
          class="px-5 py-2.5 rounded-lg bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-700 hover:to-purple-700 text-white text-sm font-medium transition cursor-pointer shrink-0"
        >
          Ask AI Agent
        </button>
      </form>

      <Show when={error()}>
        {(err) => (
          <div class="p-4 rounded-xl bg-rose-50 border border-rose-200 text-rose-800 text-sm">
            {err()}
          </div>
        )}
      </Show>

      <Show when={!loading() && summary()}>
        {(s) => (
          <>
            {/* KPI Cards (Demo Schema vs Generic Connected DB) */}
            <Show
              when={s().is_demo_schema}
              fallback={
                <section class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
                  <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs">
                    <p class="text-xs font-medium text-slate-500 uppercase tracking-wider">Connected DB</p>
                    <p class="text-xl font-bold font-mono text-indigo-700 mt-2 truncate">{s().database_name}</p>
                    <p class="text-xs text-emerald-600 mt-1">Live PostgreSQL</p>
                  </div>
                  <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs">
                    <p class="text-xs font-medium text-slate-500 uppercase tracking-wider">Public Tables</p>
                    <p class="text-2xl font-bold text-slate-900 mt-2">{s().table_count}</p>
                    <p class="text-xs text-slate-500 mt-1">Auto-discovered</p>
                  </div>
                  <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs">
                    <p class="text-xs font-medium text-slate-500 uppercase tracking-wider">Estimated Rows</p>
                    <p class="text-2xl font-bold text-slate-900 mt-2">{s().estimated_rows.toLocaleString()}</p>
                    <p class="text-xs text-purple-600 mt-1">Across all tables</p>
                  </div>
                  <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs">
                    <p class="text-xs font-medium text-slate-500 uppercase tracking-wider">Pinned Charts</p>
                    <p class="text-2xl font-bold text-slate-900 mt-2">{pinnedCharts().length}</p>
                    <p class="text-xs text-slate-500 mt-1">Live SQL cards</p>
                  </div>
                </section>
              }
            >
              <section class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
                <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs">
                  <p class="text-xs font-medium text-slate-500 uppercase tracking-wider">Total Revenue</p>
                  <p class="text-2xl font-bold text-slate-900 mt-2">{formatCurrency(s().total_revenue)}</p>
                  <p class="text-xs text-emerald-600 mt-1">From sales_orders</p>
                </div>
                <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs">
                  <p class="text-xs font-medium text-slate-500 uppercase tracking-wider">Total Purchases</p>
                  <p class="text-2xl font-bold text-slate-900 mt-2">{formatCurrency(s().total_purchase_amount)}</p>
                  <p class="text-xs text-indigo-600 mt-1">From purchase_orders</p>
                </div>
                <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs">
                  <p class="text-xs font-medium text-slate-500 uppercase tracking-wider">Total Orders</p>
                  <p class="text-2xl font-bold text-slate-900 mt-2">{s().total_orders.toLocaleString()}</p>
                  <p class="text-xs text-slate-500 mt-1">Sales + Purchase orders</p>
                </div>
                <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs">
                  <p class="text-xs font-medium text-slate-500 uppercase tracking-wider">Active Vendors</p>
                  <p class="text-2xl font-bold text-slate-900 mt-2">{s().active_vendors}</p>
                  <p class="text-xs text-purple-600 mt-1">Registered suppliers</p>
                </div>
              </section>
            </Show>

            {/* Automated Anomaly Alerts */}
            <Show when={s().anomalies && s().anomalies.length > 0}>
              <section class="bg-white rounded-xl border border-amber-200 p-4 shadow-xs space-y-2.5">
                <h3 class="text-sm font-semibold text-slate-800">Automated Anomaly Detection</h3>
                <div class="grid grid-cols-1 md:grid-cols-2 gap-2.5">
                  <For each={s().anomalies}>
                    {(alert) => (
                      <div
                        class={`px-3.5 py-2.5 rounded-lg border text-xs flex items-center justify-between gap-2 ${
                          alert.severity === 'spike'
                            ? 'bg-emerald-50 border-emerald-200 text-emerald-800'
                            : 'bg-rose-50 border-rose-200 text-rose-800'
                        }`}
                      >
                        <span>{alert.message}</span>
                        <span class="font-mono font-bold shrink-0">
                          {alert.change_pct > 0 ? `+${alert.change_pct}%` : `${alert.change_pct}%`}
                        </span>
                      </div>
                    )}
                  </For>
                </div>
              </section>
            </Show>

            {/* Revenue Chart & Recent Queries */}
            <section class="grid grid-cols-1 lg:grid-cols-3 gap-5">
              <div class="lg:col-span-2 bg-white rounded-xl border border-slate-200 p-5 shadow-xs">
                <Show
                  when={s().is_demo_schema && s().monthly_revenue.length > 0}
                  fallback={
                    <div class="h-full flex flex-col justify-center items-start space-y-3 py-6 px-2">
                      <span class="px-2.5 py-1 rounded-full bg-indigo-50 text-indigo-700 text-xs font-semibold">
                        Custom Database Mode · {s().database_name}
                      </span>
                      <h3 class="text-lg font-semibold text-slate-900">
                        Ready to analyze {s().table_count} tables ({s().estimated_rows.toLocaleString()} rows)
                      </h3>
                      <p class="text-sm text-slate-500">
                        Ask any plain-English question in the bar above or open the AI Query Workspace to generate charts and pin them here.
                      </p>
                      <div class="flex flex-wrap gap-2 pt-1">
                        <button
                          type="button"
                          onClick={() => props.onAskQuestion(`Show the top 10 tables or largest records in ${s().database_name}`)}
                          class="px-3 py-1.5 rounded-lg bg-slate-100 hover:bg-indigo-50 hover:text-indigo-700 text-xs font-medium text-slate-700 transition cursor-pointer"
                        >
                          Explore {s().database_name} data →
                        </button>
                      </div>
                    </div>
                  }
                >
                  <AutoChart config={revenueChartConfig()} heightClass="h-72" />
                </Show>
              </div>

              <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs flex flex-col">
                <h3 class="text-base font-semibold text-slate-800 mb-3">Recent Queries</h3>
                <Show
                  when={s().recent_queries.length > 0}
                  fallback={
                    <p class="text-sm text-slate-400 my-auto text-center py-8">
                      No queries executed yet. Try asking a question above!
                    </p>
                  }
                >
                  <div class="space-y-2.5 overflow-y-auto">
                    <For each={s().recent_queries}>
                      {(q) => (
                        <div class="p-3 rounded-lg bg-slate-50 border border-slate-100 text-xs space-y-1">
                          <div class="flex items-center justify-between gap-2">
                            <span
                              class={`px-1.5 py-0.5 rounded font-semibold uppercase text-[10px] ${
                                q.status === 'success'
                                  ? 'bg-emerald-100 text-emerald-700'
                                  : q.status === 'blocked'
                                  ? 'bg-amber-100 text-amber-700'
                                  : 'bg-rose-100 text-rose-700'
                              }`}
                            >
                              {q.status}
                            </span>
                            <span class="text-slate-400">{q.execution_time_ms}ms</span>
                          </div>
                          <p class="font-medium text-slate-800 line-clamp-1">
                            {q.question || 'Manual SQL Query'}
                          </p>
                          <p class="font-mono text-[11px] text-slate-500 line-clamp-1">{q.generated_sql}</p>
                        </div>
                      )}
                    </For>
                  </div>
                </Show>
              </div>
            </section>

            {/* Pinned AI Charts */}
            <Show when={pinnedCharts().length > 0}>
              <section class="space-y-3">
                <h3 class="text-base font-semibold text-slate-800">Pinned AI Charts (Live Data)</h3>
                <div class="grid grid-cols-1 lg:grid-cols-2 gap-5">
                  <For each={pinnedCharts()}>
                    {(pc) => (
                      <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-3">
                        <div class="flex items-start justify-between gap-2">
                          <div>
                            <h4 class="text-sm font-semibold text-slate-800">{pc.title}</h4>
                            <p class="text-xs text-slate-400">{pc.execution_time_ms}ms</p>
                          </div>
                          <button
                            type="button"
                            onClick={() => void handleUnpin(pc.id)}
                            class="px-2.5 py-1 rounded-lg text-xs text-rose-600 hover:bg-rose-50 transition cursor-pointer"
                          >
                            Unpin
                          </button>
                        </div>
                        <Show
                          when={!pc.error && pc.chart_config.type !== 'none'}
                          fallback={
                            <p class="text-xs text-rose-600 py-6 text-center">
                              {pc.error || 'No chartable data returned'}
                            </p>
                          }
                        >
                          <AutoChart config={pc.chart_config} heightClass="h-64" />
                        </Show>
                      </div>
                    )}
                  </For>
                </div>
              </section>
            </Show>
          </>
        )}
      </Show>
    </div>
  );
}
