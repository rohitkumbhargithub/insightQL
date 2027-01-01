import axios from 'axios';
import { createSignal, For, onMount, Show } from 'solid-js';
import {
  createReport,
  deleteReport,
  fetchReportRuns,
  fetchReports,
  runReportNow,
} from '../services/api';
import type { ReportRun, ScheduledReport } from '../types/analytics';

interface ScheduledReportsProps {
  userRole: string;
}

export default function ScheduledReports(props: ScheduledReportsProps) {
  const [reports, setReports] = createSignal<ScheduledReport[]>([]);
  const [selectedReportId, setSelectedReportId] = createSignal<number | null>(null);
  const [runs, setRuns] = createSignal<ReportRun[]>([]);
  const [title, setTitle] = createSignal('');
  const [sqlQuery, setSqlQuery] = createSignal(
    'SELECT region, ROUND(SUM(total_amount)::numeric, 2) AS revenue FROM sales_orders GROUP BY region ORDER BY revenue DESC'
  );
  const [interval, setInterval] = createSignal<'5m' | 'hourly' | 'daily'>('daily');
  const [webhookUrl, setWebhookUrl] = createSignal('');
  const [creating, setCreating] = createSignal(false);
  const [runningId, setRunningId] = createSignal<number | null>(null);
  const [error, setError] = createSignal<string | null>(null);

  const isAdmin = () => props.userRole === 'admin';

  const extractErr = (err: unknown) => {
    if (axios.isAxiosError(err)) {
      const data = err.response?.data as { error?: string } | undefined;
      if (data?.error) return data.error;
    }
    return err instanceof Error ? err.message : 'Request failed';
  };

  const loadReports = async () => {
    setError(null);
    try {
      const data = await fetchReports();
      setReports(data);
    } catch (err) {
      setError(extractErr(err));
    }
  };

  onMount(() => {
    void loadReports();
  });

  const handleCreate = async (e: Event) => {
    e.preventDefault();
    if (!isAdmin()) return;
    setCreating(true);
    setError(null);
    try {
      const created = await createReport({
        title: title().trim(),
        sql_query: sqlQuery().trim(),
        schedule_interval: interval(),
        ...(webhookUrl().trim() ? { webhook_url: webhookUrl().trim() } : {}),
      });
      setReports((prev) => [created, ...prev]);
      setTitle('');
      setWebhookUrl('');
    } catch (err) {
      setError(extractErr(err));
    } finally {
      setCreating(false);
    }
  };

  const handleRunNow = async (id: number) => {
    setRunningId(id);
    setError(null);
    try {
      await runReportNow(id);
      await loadReports();
      await handleViewRuns(id);
    } catch (err) {
      setError(extractErr(err));
    } finally {
      setRunningId(null);
    }
  };

  const handleViewRuns = async (id: number) => {
    setSelectedReportId(id);
    try {
      const data = await fetchReportRuns(id);
      setRuns(data);
    } catch (err) {
      setError(extractErr(err));
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await deleteReport(id);
      setReports((prev) => prev.filter((r) => r.id !== id));
      if (selectedReportId() === id) {
        setSelectedReportId(null);
        setRuns([]);
      }
    } catch (err) {
      setError(extractErr(err));
    }
  };

  return (
    <div class="space-y-6">
      <header class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-slate-900">Scheduled Reports</h2>
          <p class="text-sm text-slate-500 mt-1">
            Automated recurring SQL reports with live execution logs and optional Slack/Discord/HTTP webhooks.
          </p>
        </div>
        <button
          type="button"
          onClick={() => void loadReports()}
          class="px-4 py-2 rounded-lg border border-slate-200 bg-white hover:bg-slate-50 text-sm font-medium text-slate-700 transition cursor-pointer"
        >
          Refresh
        </button>
      </header>

      <Show when={!isAdmin()}>
        <div class="p-4 rounded-xl bg-amber-50 border border-amber-200 text-amber-800 text-xs">
          <strong>Viewer Mode:</strong> You can inspect scheduled reports and run history, but only <strong>Admin</strong> users can create, run, or delete schedules.
        </div>
      </Show>

      <Show when={error()}>
        {(err) => (
          <div class="p-4 rounded-xl bg-rose-50 border border-rose-200 text-rose-800 text-sm">
            {err()}
          </div>
        )}
      </Show>

      {/* Create Form (Admin Only) */}
      <Show when={isAdmin()}>
        <form onSubmit={(e) => void handleCreate(e)} class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-4">
          <h3 class="text-sm font-semibold text-slate-800">Create Scheduled Report</h3>
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <input
              type="text"
              required
              value={title()}
              onInput={(e) => setTitle(e.currentTarget.value)}
              placeholder="Report title (e.g. Daily Revenue by Region)"
              class="sm:col-span-2 px-3.5 py-2 rounded-lg border border-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
            />
            <select
              value={interval()}
              onChange={(e) => setInterval(e.currentTarget.value as '5m' | 'hourly' | 'daily')}
              class="px-3.5 py-2 rounded-lg border border-slate-200 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
            >
              <option value="5m">Every 5 Minutes</option>
              <option value="hourly">Hourly</option>
              <option value="daily">Daily</option>
            </select>
          </div>

          <textarea
            rows={3}
            required
            value={sqlQuery()}
            onInput={(e) => setSqlQuery(e.currentTarget.value)}
            placeholder="SELECT ..."
            class="w-full px-3.5 py-2.5 rounded-lg bg-slate-900 text-indigo-100 font-mono text-xs focus:outline-none focus:ring-2 focus:ring-indigo-500"
          />

          <div class="flex flex-col sm:flex-row gap-3 items-center justify-between">
            <input
              type="url"
              value={webhookUrl()}
              onInput={(e) => setWebhookUrl(e.currentTarget.value)}
              placeholder="Optional Webhook URL (https://hooks.slack.com/... or Discord/HTTP)"
              class="w-full sm:flex-1 px-3.5 py-2 rounded-lg border border-slate-200 text-xs font-mono focus:outline-none focus:ring-2 focus:ring-indigo-500"
            />
            <button
              type="submit"
              disabled={creating()}
              class="px-5 py-2 rounded-lg bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-700 hover:to-purple-700 disabled:opacity-50 text-white text-xs font-semibold transition cursor-pointer shrink-0"
            >
              {creating() ? 'Validating & Saving...' : 'Create Schedule'}
            </button>
          </div>
        </form>
      </Show>

      {/* Reports List */}
      <section class="space-y-3">
        <Show
          when={reports().length > 0}
          fallback={
            <div class="bg-white rounded-xl border border-slate-200 p-8 text-center text-sm text-slate-500">
              No scheduled reports yet. Create one above to automate SQL analytics!
            </div>
          }
        >
          <For each={reports()}>
            {(r) => (
              <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-3">
                <div class="flex flex-wrap items-start justify-between gap-3">
                  <div>
                    <div class="flex items-center gap-2">
                      <h4 class="text-sm font-semibold text-slate-900">{r.title}</h4>
                      <span class="px-2 py-0.5 rounded-full bg-indigo-50 text-indigo-700 text-[11px] font-semibold uppercase">
                        {r.schedule_interval}
                      </span>
                      <Show when={r.webhook_url}>
                        <span class="px-2 py-0.5 rounded-full bg-purple-50 text-purple-700 text-[11px] font-medium">
                          Webhook Enabled
                        </span>
                      </Show>
                    </div>
                    <p class="text-[11px] text-slate-500 mt-1">
                      Next run: {new Date(r.next_run_at).toLocaleString()}
                      {r.last_run_at ? ` · Last run: ${new Date(r.last_run_at).toLocaleString()}` : ''}
                    </p>
                  </div>

                  <div class="flex items-center gap-2 text-xs">
                    <button
                      type="button"
                      onClick={() => void handleViewRuns(r.id)}
                      class="px-3 py-1.5 rounded-lg border border-slate-200 hover:bg-slate-50 text-slate-700 font-medium cursor-pointer"
                    >
                      Run History
                    </button>
                    <Show when={isAdmin()}>
                      <button
                        type="button"
                        disabled={runningId() === r.id}
                        onClick={() => void handleRunNow(r.id)}
                        class="px-3 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-700 disabled:opacity-50 text-white font-medium cursor-pointer"
                      >
                        {runningId() === r.id ? 'Running...' : 'Run Now'}
                      </button>
                      <button
                        type="button"
                        onClick={() => void handleDelete(r.id)}
                        class="px-2.5 py-1.5 rounded-lg border border-rose-200 text-rose-600 hover:bg-rose-50 cursor-pointer"
                      >
                        Delete
                      </button>
                    </Show>
                  </div>
                </div>

                <pre class="p-3 rounded-lg bg-slate-900 text-indigo-100 font-mono text-xs overflow-x-auto">
                  {r.sql_query}
                </pre>
              </div>
            )}
          </For>
        </Show>
      </section>

      {/* Run History Drawer */}
      <Show when={selectedReportId() !== null}>
        <section class="bg-white rounded-xl border border-indigo-200 p-5 shadow-xs space-y-3">
          <div class="flex items-center justify-between">
            <h3 class="text-sm font-semibold text-slate-800">
              Execution History (Report #{selectedReportId()})
            </h3>
            <button
              type="button"
              onClick={() => setSelectedReportId(null)}
              class="text-xs text-slate-500 hover:text-slate-800 cursor-pointer"
            >
              Close
            </button>
          </div>
          <Show
            when={runs().length > 0}
            fallback={<p class="text-xs text-slate-500">No executions recorded yet. Click Run Now to test.</p>}
          >
            <div class="space-y-2">
              <For each={runs()}>
                {(run) => (
                  <div class="p-3 rounded-lg bg-slate-50 border border-slate-100 text-xs space-y-1.5">
                    <div class="flex flex-wrap items-center justify-between gap-2">
                      <div class="flex items-center gap-2">
                        <span
                          class={`px-2 py-0.5 rounded font-semibold uppercase text-[10px] ${
                            run.status === 'success'
                              ? 'bg-emerald-100 text-emerald-700'
                              : 'bg-rose-100 text-rose-700'
                          }`}
                        >
                          {run.status}
                        </span>
                        <span class="text-slate-700 font-medium">
                          {run.row_count} rows · {run.execution_time_ms}ms
                        </span>
                        <Show when={run.webhook_status}>
                          <span class="px-1.5 py-0.5 rounded bg-purple-100 text-purple-700 text-[10px] font-medium">
                            Webhook: {run.webhook_status}
                          </span>
                        </Show>
                      </div>
                      <span class="text-slate-400">{new Date(run.ran_at).toLocaleString()}</span>
                    </div>
                    <Show when={run.error_message}>
                      <p class="text-rose-700">{run.error_message}</p>
                    </Show>
                    <Show when={run.sample_rows && run.sample_rows.length > 0}>
                      <pre class="p-2 rounded bg-white border border-slate-200 font-mono text-[11px] text-slate-700 overflow-x-auto">
                        {JSON.stringify(run.sample_rows, null, 2)}
                      </pre>
                    </Show>
                  </div>
                )}
              </For>
            </div>
          </Show>
        </section>
      </Show>
    </div>
  );
}
