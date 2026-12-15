import { createSignal, For, onMount, Show } from 'solid-js';
import { fetchRelationships, fetchSchema } from '../services/api';
import type { Relationship, TableSchema } from '../types/schema';

export default function SchemaExplorer() {
  const [tables, setTables] = createSignal<TableSchema[]>([]);
  const [relationships, setRelationships] = createSignal<Relationship[]>([]);
  const [search, setSearch] = createSignal('');
  const [loading, setLoading] = createSignal(true);
  const [error, setError] = createSignal<string | null>(null);

  const loadSchema = async () => {
    setLoading(true);
    setError(null);
    try {
      const [schemaData, relData] = await Promise.all([fetchSchema(), fetchRelationships()]);
      setTables(schemaData);
      setRelationships(relData);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unable to load schema');
    } finally {
      setLoading(false);
    }
  };

  onMount(() => {
    void loadSchema();
  });

  const filteredTables = () => {
    const q = search().trim().toLowerCase();
    if (!q) return tables();
    return tables().filter(
      (t) =>
        t.table_name.toLowerCase().includes(q) ||
        t.columns.some((c) => c.name.toLowerCase().includes(q))
    );
  };

  return (
    <div class="space-y-6">
      <header class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 class="text-2xl font-bold text-slate-900">Database Schema Explorer</h2>
          <p class="text-sm text-slate-500 mt-1">
            Connected to Go backend at{' '}
            <code class="px-1.5 py-0.5 rounded bg-slate-100 text-indigo-700">
              {import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'}
            </code>
          </p>
        </div>

        <div class="flex items-center gap-3">
          <input
            type="text"
            value={search()}
            onInput={(e) => setSearch(e.currentTarget.value)}
            placeholder="Filter tables or columns..."
            class="px-3.5 py-2 rounded-lg border border-slate-200 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
          />
          <button
            type="button"
            onClick={() => void loadSchema()}
            class="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-700 text-white text-sm font-medium transition cursor-pointer"
          >
            Refresh Connection
          </button>
        </div>
      </header>

      <Show when={error()}>
        {(errMsg) => (
          <div class="p-4 rounded-xl bg-rose-50 border border-rose-200 text-rose-800 text-sm">
            <strong>Connection Error:</strong> {errMsg()}
          </div>
        )}
      </Show>

      <Show when={!loading() && !error()}>
        <section class="grid grid-cols-1 md:grid-cols-2 gap-5">
          <For each={filteredTables()}>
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
    </div>
  );
}
