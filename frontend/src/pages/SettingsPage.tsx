import { createSignal, onMount, Show } from 'solid-js';
import { fetchHealth, fetchSettings } from '../services/api';
import type { SettingsInfo } from '../types/analytics';
import type { HealthResponse } from '../types/schema';

export default function SettingsPage() {
  const [settings, setSettings] = createSignal<SettingsInfo | null>(null);
  const [health, setHealth] = createSignal<HealthResponse | null>(null);
  const [error, setError] = createSignal<string | null>(null);

  onMount(async () => {
    try {
      const [s, h] = await Promise.all([fetchSettings(), fetchHealth()]);
      setSettings(s);
      setHealth(h);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load settings');
    }
  });

  return (
    <div class="space-y-6 max-w-3xl">
      <header>
        <h2 class="text-2xl font-bold text-slate-900">Settings & Security Limits</h2>
        <p class="text-sm text-slate-500 mt-1">
          Active configuration loaded from <code class="px-1.5 py-0.5 rounded bg-slate-100 text-indigo-700">backend/.env</code>
        </p>
      </header>

      <Show when={error()}>
        {(err) => (
          <div class="p-4 rounded-xl bg-rose-50 border border-rose-200 text-rose-800 text-sm">
            {err()}
          </div>
        )}
      </Show>

      <Show when={settings()}>
        {(s) => (
          <div class="space-y-4">
            <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-3">
              <h3 class="text-sm font-semibold text-slate-800">Database Connection</h3>
              <div class="grid grid-cols-2 gap-4 text-sm">
                <div>
                  <span class="text-slate-500 block text-xs">Status</span>
                  <span class="font-medium text-emerald-700">
                    {health()?.database || 'unknown'}
                  </span>
                </div>
                <div>
                  <span class="text-slate-500 block text-xs">Database Name</span>
                  <span class="font-mono text-slate-800">{s().database_name || 'insightql_demo'}</span>
                </div>
              </div>
            </section>

            <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-3">
              <h3 class="text-sm font-semibold text-slate-800">AI Provider Configuration</h3>
              <div class="grid grid-cols-2 gap-4 text-sm">
                <div>
                  <span class="text-slate-500 block text-xs">Provider</span>
                  <span class="font-mono font-medium text-indigo-700 uppercase">{s().ai_provider}</span>
                </div>
                <div>
                  <span class="text-slate-500 block text-xs">Model</span>
                  <span class="font-mono text-slate-800">{s().ai_model}</span>
                </div>
              </div>
              <p class="text-xs text-slate-500">
                To switch between Gemini and OpenAI or set your API key, update{' '}
                <code class="font-mono">AI_PROVIDER</code>, <code class="font-mono">AI_MODEL</code>, and{' '}
                <code class="font-mono">GEMINI_API_KEY</code> / <code class="font-mono">OPENAI_API_KEY</code> in{' '}
                <code class="font-mono">backend/.env</code>.
              </p>
            </section>

            <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-3">
              <h3 class="text-sm font-semibold text-slate-800">Query Guardrails</h3>
              <div class="grid grid-cols-2 gap-4 text-sm">
                <div>
                  <span class="text-slate-500 block text-xs">Statement Timeout</span>
                  <span class="font-mono text-slate-800">{s().query_timeout_ms} ms</span>
                </div>
                <div>
                  <span class="text-slate-500 block text-xs">Maximum Returned Rows</span>
                  <span class="font-mono text-slate-800">{s().max_query_rows} rows</span>
                </div>
              </div>
            </section>
          </div>
        )}
      </Show>
    </div>
  );
}
