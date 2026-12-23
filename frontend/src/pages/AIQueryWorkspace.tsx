import axios from 'axios';
import { createEffect, createSignal, For, Show } from 'solid-js';
import AutoChart from '../charts/AutoChart';
import ResultsTable from '../components/ResultsTable';
import { askAI, executeSQL, validateSQL } from '../services/api';
import type { AgentStep, ChartConfig } from '../types/analytics';

interface AIQueryWorkspaceProps {
  initialQuestion?: string;
  initialSQL?: string;
  onConsumedInitial?: () => void;
}

const EXAMPLE_QUESTIONS = [
  'Show the top 5 vendors by purchase amount.',
  'Show monthly sales for the last 6 months.',
  'Which region generated the highest revenue?',
  "Compare this month's sales with last month's sales.",
  'Which products have the highest sales?',
];

export default function AIQueryWorkspace(props: AIQueryWorkspaceProps) {
  const [question, setQuestion] = createSignal('');
  const [sql, setSql] = createSignal('');
  const [validationStatus, setValidationStatus] = createSignal<'idle' | 'valid' | 'invalid'>('idle');
  const [validationErrors, setValidationErrors] = createSignal<string[]>([]);
  const [columns, setColumns] = createSignal<string[]>([]);
  const [rows, setRows] = createSignal<Record<string, unknown>[]>([]);
  const [execTimeMs, setExecTimeMs] = createSignal<number | null>(null);
  const [chartConfig, setChartConfig] = createSignal<ChartConfig>({ type: 'none' });
  const [explanation, setExplanation] = createSignal('');
  const [agentTrace, setAgentTrace] = createSignal<AgentStep[]>([]);
  const [showTrace, setShowTrace] = createSignal(true);
  const [aiLoading, setAiLoading] = createSignal(false);
  const [sqlLoading, setSqlLoading] = createSignal(false);
  const [error, setError] = createSignal<string | null>(null);

  const extractApiError = (err: unknown): string => {
    if (axios.isAxiosError(err)) {
      const data = err.response?.data as { error?: string } | undefined;
      if (data?.error) return data.error;
      return err.message;
    }
    return err instanceof Error ? err.message : 'Request failed';
  };

  const handleAskAI = async (customQuestion?: string) => {
    const q = (customQuestion ?? question()).trim();
    if (!q) return;
    if (customQuestion) setQuestion(customQuestion);

    setAiLoading(true);
    setError(null);
    setValidationErrors([]);
    try {
      const res = await askAI(q);
      setSql(res.sql);
      setValidationStatus('valid');
      setColumns(res.columns || []);
      setRows(res.rows || []);
      setExecTimeMs(res.execution_time_ms);
      setChartConfig(res.chart_config || { type: 'none' });
      setExplanation(res.explanation || '');
      setAgentTrace(res.agent_trace || []);
    } catch (err) {
      setError(extractApiError(err));
    } finally {
      setAiLoading(false);
    }
  };

  const handleValidateSQL = async () => {
    const raw = sql().trim();
    if (!raw) return;
    setError(null);
    try {
      const res = await validateSQL(raw);
      if (res.valid) {
        setValidationStatus('valid');
        setValidationErrors([]);
        if (res.normalized_sql) setSql(res.normalized_sql);
      } else {
        setValidationStatus('invalid');
        setValidationErrors(res.errors || ['SQL validation failed']);
      }
    } catch (err) {
      if (axios.isAxiosError(err) && err.response?.data) {
        const data = err.response.data as { errors?: string[] };
        setValidationStatus('invalid');
        setValidationErrors(data.errors || [extractApiError(err)]);
      } else {
        setError(extractApiError(err));
      }
    }
  };

  const handleExecuteSQL = async () => {
    const raw = sql().trim();
    if (!raw) return;
    setSqlLoading(true);
    setError(null);
    setValidationErrors([]);
    try {
      const res = await executeSQL(raw, question().trim() || 'Manual SQL Execution');
      setSql(res.sql);
      setValidationStatus('valid');
      setColumns(res.columns || []);
      setRows(res.rows || []);
      setExecTimeMs(res.execution_time_ms);
      setChartConfig(res.chart_config || { type: 'none' });
    } catch (err) {
      setValidationStatus('invalid');
      setError(extractApiError(err));
    } finally {
      setSqlLoading(false);
    }
  };

  createEffect(() => {
    if (props.initialQuestion) {
      const q = props.initialQuestion;
      const s = props.initialSQL;
      props.onConsumedInitial?.();
      if (s) {
        setQuestion(q);
        setSql(s);
        void handleExecuteSQL();
      } else {
        void handleAskAI(q);
      }
    }
  });

  return (
    <div class="space-y-6">
      <header>
        <h2 class="text-2xl font-bold text-slate-900">AI Query Workspace</h2>
        <p class="text-sm text-slate-500 mt-1">
          Ask questions in plain English. The Agentic AI orchestrator discovers the schema, validates SQL via AST, and runs read-only queries.
        </p>
      </header>

      {/* Question Input Card */}
      <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-4">
        <div class="space-y-2">
          <label class="text-sm font-semibold text-slate-700 block">Natural Language Question</label>
          <textarea
            rows={3}
            value={question()}
            onInput={(e) => setQuestion(e.currentTarget.value)}
            placeholder="e.g., Compare the top 5 vendors by purchase amount this month and last month..."
            class="w-full px-4 py-3 rounded-xl border border-slate-200 focus:outline-none focus:ring-2 focus:ring-indigo-500 text-sm resize-y"
          />
        </div>

        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap gap-2">
            <For each={EXAMPLE_QUESTIONS}>
              {(ex) => (
                <button
                  type="button"
                  onClick={() => setQuestion(ex)}
                  class="px-2.5 py-1 rounded-lg bg-slate-100 hover:bg-indigo-50 hover:text-indigo-700 text-xs text-slate-600 transition cursor-pointer"
                >
                  {ex}
                </button>
              )}
            </For>
          </div>

          <button
            type="button"
            disabled={aiLoading()}
            onClick={() => void handleAskAI()}
            class="px-5 py-2.5 rounded-lg bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-700 hover:to-purple-700 disabled:opacity-50 text-white text-sm font-medium transition cursor-pointer shrink-0"
          >
            {aiLoading() ? 'Agent Thinking...' : 'Ask AI'}
          </button>
        </div>
      </section>

      <Show when={error()}>
        {(err) => (
          <div class="p-4 rounded-xl bg-rose-50 border border-rose-200 text-rose-800 text-sm">
            <strong>Error:</strong> {err()}
          </div>
        )}
      </Show>

      {/* Agentic AI Tool Trace */}
      <Show when={agentTrace().length > 0}>
        <section class="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
          <button
            type="button"
            onClick={() => setShowTrace(!showTrace())}
            class="w-full px-4 py-3 bg-slate-50 border-b border-slate-200 flex items-center justify-between text-sm font-semibold text-slate-800 cursor-pointer"
          >
            <span>Agentic AI Tool Trace ({agentTrace().length} steps)</span>
            <span class="text-xs text-indigo-600">{showTrace() ? 'Hide' : 'Show'}</span>
          </button>
          <Show when={showTrace()}>
            <div class="p-4 space-y-2">
              <For each={agentTrace()}>
                {(step) => (
                  <div class="flex items-center justify-between gap-3 text-xs px-3 py-2 rounded-lg bg-slate-50 border border-slate-100">
                    <div class="flex items-center gap-2.5">
                      <span class="w-5 h-5 rounded-full bg-indigo-100 text-indigo-700 font-bold flex items-center justify-center text-[11px]">
                        {step.step}
                      </span>
                      <span class="font-mono font-semibold text-slate-800">{step.tool}</span>
                      <span class="text-slate-600">{step.summary}</span>
                    </div>
                    <span
                      class={`px-2 py-0.5 rounded font-semibold uppercase text-[10px] ${
                        step.status === 'success'
                          ? 'bg-emerald-100 text-emerald-700'
                          : 'bg-rose-100 text-rose-700'
                      }`}
                    >
                      {step.status}
                    </span>
                  </div>
                )}
              </For>
            </div>
          </Show>
        </section>
      </Show>

      {/* AI Explanation */}
      <Show when={explanation()}>
        <section class="p-4 rounded-xl bg-indigo-50/70 border border-indigo-200 text-sm text-slate-800">
          <span class="font-semibold text-indigo-800">AI Insight: </span>
          {explanation()}
        </section>
      </Show>

      {/* Generated SQL Preview & Manual Controls */}
      <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2.5">
            <h3 class="text-sm font-semibold text-slate-800">Generated SQL Preview</h3>
            <Show when={validationStatus() !== 'idle'}>
              <span
                class={`px-2 py-0.5 rounded-full text-xs font-semibold ${
                  validationStatus() === 'valid'
                    ? 'bg-emerald-100 text-emerald-700'
                    : 'bg-rose-100 text-rose-700'
                }`}
              >
                {validationStatus() === 'valid' ? 'Validated (Read-Only)' : 'Blocked / Invalid'}
              </span>
            </Show>
            <Show when={execTimeMs() !== null}>
              <span class="text-xs text-slate-500">Executed in {execTimeMs()}ms</span>
            </Show>
          </div>

          <div class="flex items-center gap-2">
            <button
              type="button"
              onClick={() => void handleValidateSQL()}
              class="px-3 py-1.5 rounded-lg border border-slate-200 hover:bg-slate-50 text-xs font-medium text-slate-700 transition cursor-pointer"
            >
              Validate SQL
            </button>
            <button
              type="button"
              disabled={sqlLoading()}
              onClick={() => void handleExecuteSQL()}
              class="px-4 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-700 disabled:opacity-50 text-white text-xs font-medium transition cursor-pointer"
            >
              {sqlLoading() ? 'Running...' : 'Execute Query'}
            </button>
          </div>
        </div>

        <textarea
          rows={4}
          value={sql()}
          onInput={(e) => {
            setSql(e.currentTarget.value);
            setValidationStatus('idle');
          }}
          placeholder="SELECT ..."
          class="w-full px-3.5 py-2.5 rounded-lg bg-slate-900 text-indigo-100 font-mono text-xs focus:outline-none focus:ring-2 focus:ring-indigo-500"
        />

        <Show when={validationErrors().length > 0}>
          <ul class="text-xs text-rose-700 bg-rose-50 border border-rose-200 rounded-lg p-3 list-disc list-inside space-y-1">
            <For each={validationErrors()}>{(e) => <li>{e}</li>}</For>
          </ul>
        </Show>
      </section>

      {/* Auto-Generated Chart with Type Switcher */}
      <Show when={chartConfig().labels?.length}>
        <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-3">
          <div class="flex items-center justify-between">
            <h3 class="text-sm font-semibold text-slate-800">Visualization</h3>
            <div class="flex items-center gap-1.5 text-xs">
              <For each={['bar', 'line', 'doughnut', 'none'] as const}>
                {(t) => (
                  <button
                    type="button"
                    onClick={() => setChartConfig((prev) => ({ ...prev, type: t }))}
                    class={`px-2.5 py-1 rounded-lg capitalize font-medium transition cursor-pointer ${
                      chartConfig().type === t
                        ? 'bg-indigo-600 text-white'
                        : 'bg-slate-100 text-slate-600 hover:bg-slate-200'
                    }`}
                  >
                    {t === 'none' ? 'Hide' : t}
                  </button>
                )}
              </For>
            </div>
          </div>
          <Show when={chartConfig().type !== 'none'}>
            <AutoChart config={chartConfig()} heightClass="h-80" />
          </Show>
        </section>
      </Show>

      {/* Results Table */}
      <Show when={columns().length > 0}>
        <ResultsTable columns={columns()} rows={rows()} />
      </Show>
    </div>
  );
}
