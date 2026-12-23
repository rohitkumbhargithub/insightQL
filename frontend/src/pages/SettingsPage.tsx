import { createSignal, onMount, Show } from 'solid-js';
import { fetchHealth, fetchSettings, updateSettings } from '../services/api';
import type { SettingsInfo } from '../types/analytics';
import type { HealthResponse } from '../types/schema';

export default function SettingsPage() {
  const [settings, setSettings] = createSignal<SettingsInfo | null>(null);
  const [health, setHealth] = createSignal<HealthResponse | null>(null);
  const [aiProvider, setAiProvider] = createSignal('gemini');
  const [aiModel, setAiModel] = createSignal('gemini-3.5-flash-lite');
  const [timeoutMs, setTimeoutMs] = createSignal(5000);
  const [maxRows, setMaxRows] = createSignal(500);
  const [saving, setSaving] = createSignal(false);
  const [savedMsg, setSavedMsg] = createSignal<string | null>(null);
  const [error, setError] = createSignal<string | null>(null);

  onMount(async () => {
    try {
      const [s, h] = await Promise.all([fetchSettings(), fetchHealth()]);
      setSettings(s);
      setHealth(h);
      setAiProvider(s.ai_provider);
      setAiModel(s.ai_model);
      setTimeoutMs(s.query_timeout_ms);
      setMaxRows(s.max_query_rows);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load settings');
    }
  });

  const handleSave = async (e: Event) => {
    e.preventDefault();
    setSaving(true);
    setError(null);
    setSavedMsg(null);
    try {
      const updated = await updateSettings({
        ai_provider: aiProvider(),
        ai_model: aiModel(),
        query_timeout_ms: Number(timeoutMs()),
        max_query_rows: Number(maxRows()),
      });
      setSettings(updated);
      setSavedMsg('Runtime settings updated!');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save settings');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div class="space-y-6 max-w-3xl">
      <header>
        <h2 class="text-2xl font-bold text-slate-900">Settings & Security Limits</h2>
        <p class="text-sm text-slate-500 mt-1">
          View database status and adjust runtime AI & query guardrails
        </p>
      </header>

      <Show when={error()}>
        {(err) => (
          <div class="p-4 rounded-xl bg-rose-50 border border-rose-200 text-rose-800 text-sm">
            {err()}
          </div>
        )}
      </Show>

      <Show when={savedMsg()}>
        {(msg) => (
          <div class="p-4 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800 text-sm">
            {msg()}
          </div>
        )}
      </Show>

      <Show when={settings()}>
        {(s) => (
          <form onSubmit={(e) => void handleSave(e)} class="space-y-4">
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

            <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-4">
              <h3 class="text-sm font-semibold text-slate-800">AI Provider Configuration</h3>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-sm">
                <div>
                  <label class="text-slate-600 block text-xs font-medium mb-1">Provider</label>
                  <select
                    value={aiProvider()}
                    onChange={(e) => setAiProvider(e.currentTarget.value)}
                    class="w-full px-3 py-2 rounded-lg border border-slate-200 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
                  >
                    <option value="gemini">Gemini</option>
                    <option value="openai">OpenAI</option>
                  </select>
                </div>
                <div>
                  <label class="text-slate-600 block text-xs font-medium mb-1">Model</label>
                  <input
                    type="text"
                    value={aiModel()}
                    onInput={(e) => setAiModel(e.currentTarget.value)}
                    class="w-full px-3 py-2 rounded-lg border border-slate-200 font-mono text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
                  />
                </div>
              </div>
              <p class="text-xs text-slate-500">
                API keys (<code class="font-mono">GEMINI_API_KEY</code> / <code class="font-mono">OPENAI_API_KEY</code>) are read securely from <code class="font-mono">backend/.env</code>.
              </p>
            </section>

            <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-4">
              <h3 class="text-sm font-semibold text-slate-800">Query Guardrails</h3>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-sm">
                <div>
                  <label class="text-slate-600 block text-xs font-medium mb-1">Statement Timeout (ms)</label>
                  <input
                    type="number"
                    min={500}
                    max={30000}
                    value={timeoutMs()}
                    onInput={(e) => setTimeoutMs(Number(e.currentTarget.value))}
                    class="w-full px-3 py-2 rounded-lg border border-slate-200 font-mono text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
                  />
                </div>
                <div>
                  <label class="text-slate-600 block text-xs font-medium mb-1">Maximum Returned Rows</label>
                  <input
                    type="number"
                    min={10}
                    max={5000}
                    value={maxRows()}
                    onInput={(e) => setMaxRows(Number(e.currentTarget.value))}
                    class="w-full px-3 py-2 rounded-lg border border-slate-200 font-mono text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
                  />
                </div>
              </div>
            </section>

            <div class="flex justify-end">
              <button
                type="submit"
                disabled={saving()}
                class="px-5 py-2.5 rounded-lg bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-700 hover:to-purple-700 disabled:opacity-50 text-white text-sm font-medium transition cursor-pointer"
              >
                {saving() ? 'Saving...' : 'Save Runtime Settings'}
              </button>
            </div>
          </form>
        )}
      </Show>
    </div>
  );
}
