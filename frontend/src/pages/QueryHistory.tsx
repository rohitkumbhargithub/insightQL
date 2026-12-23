import { createSignal, For, onMount, Show } from 'solid-js';
import { clearQueryHistory, fetchQueryHistory } from '../services/api';
import type { QueryHistoryItem } from '../types/analytics';

interface QueryHistoryProps {
  onRerun: (question: string, sql: string) => void;
}

export default function QueryHistory(props: QueryHistoryProps) {
  const [items, setItems] = createSignal<QueryHistoryItem[]>([]);
  const [loading, setLoading] = createSignal(true);
  const [error, setError] = createSignal<string | null>(null);

  const loadHistory = async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await fetchQueryHistory(50);
      setItems(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load query history');
    } finally {
      setLoading(false);
    }
  };

  onMount(() => {
    void loadHistory();
  });

  const handleClear = async () => {
    try {
      await clearQueryHistory();
      setItems([]);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to clear query history');
    }
  };

  return (
    <div class="space-y-6">
      <header class="flex items-center justify-between">
        <div>
          <h2 class="text-2xl font-bold text-slate-900">Query History</h2>
          <p class="text-sm text-slate-500 mt-1">Audit log of all AI-generated and manual SQL queries</p>
        </div>
        <div class="flex items-center gap-2">
          <Show when={items().length > 0}>
            <button
              type="button"
              onClick={() => void handleClear()}
              class="px-4 py-2 rounded-lg border border-rose-200 bg-rose-50 hover:bg-rose-100 text-sm font-medium text-rose-700 transition cursor-pointer"
            >
              Clear History
            </button>
          </Show>
          <button
            type="button"
            onClick={() => void loadHistory()}
            class="px-4 py-2 rounded-lg border border-slate-200 bg-white hover:bg-slate-50 text-sm font-medium text-slate-700 transition cursor-pointer"
          >
            Refresh
          </button>
        </div>
      </header>

      <Show when={error()}>
        {(err) => (
          <div class="p-4 rounded-xl bg-rose-50 border border-rose-200 text-rose-800 text-sm">
            {err()}
          </div>
        )}
      </Show>

      <Show when={!loading()}>
        <div class="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
          <Show
            when={items().length > 0}
            fallback={
              <div class="p-8 text-center text-sm text-slate-500">
                No query history yet. Run a question in the AI Query Workspace!
              </div>
            }
          >
            <div class="overflow-x-auto">
              <table class="min-w-full divide-y divide-slate-200 text-sm">
                <thead class="bg-slate-50">
                  <tr>
                    <th class="px-4 py-3 text-left text-xs font-semibold text-slate-600 uppercase">Status</th>
                    <th class="px-4 py-3 text-left text-xs font-semibold text-slate-600 uppercase">Question</th>
                    <th class="px-4 py-3 text-left text-xs font-semibold text-slate-600 uppercase">SQL</th>
                    <th class="px-4 py-3 text-left text-xs font-semibold text-slate-600 uppercase">Time</th>
                    <th class="px-4 py-3 text-left text-xs font-semibold text-slate-600 uppercase">Rows</th>
                    <th class="px-4 py-3 text-right text-xs font-semibold text-slate-600 uppercase">Action</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-100">
                  <For each={items()}>
                    {(item) => (
                      <tr class="hover:bg-slate-50/70">
                        <td class="px-4 py-3 whitespace-nowrap">
                          <span
                            class={`px-2 py-0.5 rounded-full text-[11px] font-semibold uppercase ${
                              item.status === 'success'
                                ? 'bg-emerald-100 text-emerald-700'
                                : item.status === 'blocked'
                                ? 'bg-amber-100 text-amber-700'
                                : 'bg-rose-100 text-rose-700'
                            }`}
                          >
                            {item.status}
                          </span>
                        </td>
                        <td class="px-4 py-3 text-slate-800 max-w-xs truncate">
                          {item.question || 'Manual SQL'}
                        </td>
                        <td class="px-4 py-3 font-mono text-xs text-slate-600 max-w-md truncate">
                          {item.generated_sql}
                        </td>
                        <td class="px-4 py-3 text-xs text-slate-500 whitespace-nowrap">
                          {item.execution_time_ms}ms
                        </td>
                        <td class="px-4 py-3 text-xs text-slate-500 whitespace-nowrap">
                          {item.row_count}
                        </td>
                        <td class="px-4 py-3 text-right whitespace-nowrap">
                          <button
                            type="button"
                            onClick={() => props.onRerun(item.question || 'Re-run query', item.generated_sql)}
                            class="px-3 py-1 rounded-lg bg-indigo-50 hover:bg-indigo-100 text-indigo-700 text-xs font-medium transition cursor-pointer"
                          >
                            Re-run
                          </button>
                        </td>
                      </tr>
                    )}
                  </For>
                </tbody>
              </table>
            </div>
          </Show>
        </div>
      </Show>
    </div>
  );
}
