import { createSignal, For, onMount, Show } from 'solid-js';
import { fetchHealth, fetchRelationships, fetchSchema } from './services/api';
import type { HealthResponse, Relationship, TableSchema } from './types/schema';

export default function App() {
  const [health, setHealth] = createSignal<HealthResponse | null>(null);
  const [tables, setTables] = createSignal<TableSchema[]>([]);
  const [relationships, setRelationships] = createSignal<Relationship[]>([]);
  const [loading, setLoading] = createSignal(true);
  const [error, setError] = createSignal<string | null>(null);

  const loadBackendData = async () => {
    setLoading(true);
    setError(null);
    try {
      const [healthData, schemaData, relData] = await Promise.all([
        fetchHealth(),
        fetchSchema(),
        fetchRelationships(),
      ]);
      setHealth(healthData);
      setTables(schemaData);
      setRelationships(relData);
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Unable to reach Go backend';
      setError(msg);
      setHealth(null);
    } finally {
      setLoading(false);
    }
  };

  onMount(() => {
    void loadBackendData();
  });

  return (
    <div class="min-h-screen flex bg-slate-50 text-slate-900">
      {/* Sidebar */}
      <aside class="w-64 bg-white border-r border-slate-200 flex flex-col justify-between p-5 shrink-0">
        <div>
          <div class="flex items-center gap-2.5 mb-8">
            <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-indigo-600 to-purple-600 flex items-center justify-center text-white font-bold shadow-sm">
              IQ
            </div>
            <div>
              <h1 class="text-lg font-bold tracking-tight text-slate-900">InsightQL</h1>
              <p class="text-xs text-slate-500">AI SQL Analytics</p>
            </div>
          </div>

          <nav class="space-y-1 text-sm font-medium">
            <div class="px-3 py-2 rounded-lg bg-indigo-50 text-indigo-700">
              Schema Explorer (Phase 1)
            </div>
            <div class="px-3 py-2 rounded-lg text-slate-400 cursor-not-allowed">
              Analytics Dashboard (Phase 4)
            </div>
            <div class="px-3 py-2 rounded-lg text-slate-400 cursor-not-allowed">
              AI Query Workspace (Phase 4)
            </div>
            <div class="px-3 py-2 rounded-lg text-slate-400 cursor-not-allowed">
              Query History (Phase 4)
            </div>
          </nav>
        </div>

        <div class="p-3 rounded-xl bg-slate-50 border border-slate-200 text-xs space-y-1.5">
          <div class="font-semibold text-slate-700">Backend Connection</div>
          <Show
            when={health()}
            fallback={
              <div class="flex items-center gap-2 text-rose-600">
                <span class="w-2 h-2 rounded-full bg-rose-500" />
                <span>{loading() ? 'Checking...' : 'Disconnected'}</span>
              </div>
            }
          >
            {(h) => (
              <div class="space-y-1 text-emerald-700">
                <div class="flex items-center gap-2">
                  <span class="w-2 h-2 rounded-full bg-emerald-500" />
                  <span>API: {h().status} · DB: {h().database}</span>
                </div>
                <Show when={h().database_name}>
                  <div class="text-[11px] font-mono text-slate-600 pl-4">
                    Database: {h().database_name}
                  </div>
                </Show>
              </div>
            )}
          </Show>
        </div>
      </aside>

      {/* Main Content */}
      <main class="flex-1 p-8 max-w-6xl">
        <header class="flex items-center justify-between mb-6">
          <div>
            <h2 class="text-2xl font-bold text-slate-900">Database Schema Explorer</h2>
            <p class="text-sm text-slate-500 mt-1">
              Connected to Go backend at{' '}
              <code class="px-1.5 py-0.5 rounded bg-slate-100 text-indigo-700">
                {import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'}
              </code>
            </p>
          </div>
          <button
            type="button"
            onClick={() => void loadBackendData()}
            class="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-700 text-white text-sm font-medium transition cursor-pointer"
          >
            Refresh Connection
          </button>
        </header>

        <Show when={error()}>
          {(errMsg) => (
            <div class="mb-6 p-4 rounded-xl bg-rose-50 border border-rose-200 text-rose-800 text-sm">
              <strong>Connection Error:</strong> {errMsg()}. Make sure PostgreSQL is running and
              start the Go server with <code class="font-mono">go run ./cmd/server</code>.
            </div>
          )}
        </Show>

        <Show when={!loading() && !error()}>
          {/* Tables Grid */}
          <section class="grid grid-cols-1 md:grid-cols-2 gap-5 mb-8">
            <For each={tables()}>
              {(table) => (
                <div class="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
                  <div class="px-4 py-3 bg-slate-50 border-b border-slate-200 flex items-center justify-between">
                    <span class="font-semibold text-slate-800">{table.table_name}</span>
                    <span class="text-xs text-slate-500">{table.columns.length} columns</span>
                  </div>
                  <div class="divide-y divide-slate-100">
                    <For each={table.columns}>
                      {(col) => (
                        <div class="px-4 py-2.5 flex items-center justify-between text-sm">
                          <div class="flex items-center gap-2">
                            <span class="font-mono text-slate-800">{col.name}</span>
                            <Show when={col.is_primary_key}>
                              <span class="px-1.5 py-0.5 text-[10px] font-semibold rounded bg-purple-100 text-purple-700">
                                PK
                              </span>
                            </Show>
                            <Show when={col.is_foreign_key}>
                              <span class="px-1.5 py-0.5 text-[10px] font-semibold rounded bg-blue-100 text-blue-700">
                                FK
                              </span>
                            </Show>
                          </div>
                          <span class="text-xs font-mono text-slate-500">{col.data_type}</span>
                        </div>
                      )}
                    </For>
                  </div>
                </div>
              )}
            </For>
          </section>

          {/* Relationships */}
          <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs">
            <h3 class="text-base font-semibold text-slate-800 mb-3">Foreign Key Relationships</h3>
            <div class="space-y-2">
              <For each={relationships()}>
                {(rel) => (
                  <div class="flex items-center gap-2 text-sm font-mono text-slate-700 bg-slate-50 px-3 py-2 rounded-lg border border-slate-100">
                    <span class="text-indigo-700">
                      {rel.source_table}.{rel.source_column}
                    </span>
                    <span class="text-slate-400">→</span>
                    <span class="text-purple-700">
                      {rel.target_table}.{rel.target_column}
                    </span>
                  </div>
                )}
              </For>
            </div>
          </section>
        </Show>
      </main>
    </div>
  );
}
