import { createSignal, For, onMount, Show } from 'solid-js';
import { fetchRelationships, fetchSchema } from '../services/api';
import type { Relationship, TableSchema } from '../types/schema';

const ER_POSITIONS: Record<string, { x: number; y: number }> = {
  vendors: { x: 40, y: 40 },
  purchase_orders: { x: 340, y: 40 },
  products: { x: 640, y: 40 },
  sales_orders: { x: 340, y: 260 },
  employees: { x: 40, y: 260 },
};

const BOX_WIDTH = 230;
const BOX_HEADER = 34;

export default function SchemaExplorer() {
  const [tables, setTables] = createSignal<TableSchema[]>([]);
  const [relationships, setRelationships] = createSignal<Relationship[]>([]);
  const [search, setSearch] = createSignal('');
  const [viewMode, setViewMode] = createSignal<'cards' | 'er'>('cards');
  const [selectedTable, setSelectedTable] = createSignal<string | null>(null);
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

  const isTableConnected = (tableName: string) => {
    const sel = selectedTable();
    if (!sel) return true;
    if (sel === tableName) return true;
    return relationships().some(
      (r) =>
        (r.source_table === sel && r.target_table === tableName) ||
        (r.target_table === sel && r.source_table === tableName)
    );
  };

  const isRelHighlighted = (rel: Relationship) => {
    const sel = selectedTable();
    if (!sel) return true;
    return rel.source_table === sel || rel.target_table === sel;
  };

  const getEdgePath = (rel: Relationship) => {
    const src = ER_POSITIONS[rel.source_table];
    const tgt = ER_POSITIONS[rel.target_table];
    if (!src || !tgt) return '';

    const x1 = src.x + BOX_WIDTH / 2;
    const y1 = src.y + BOX_HEADER + 20;
    const x2 = tgt.x + BOX_WIDTH / 2;
    const y2 = tgt.y + BOX_HEADER + 20;
    const mx = (x1 + x2) / 2;
    return `M ${x1} ${y1} C ${mx} ${y1}, ${mx} ${y2}, ${x2} ${y2}`;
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

        <div class="flex flex-wrap items-center gap-3">
          <div class="flex rounded-lg bg-slate-200/70 p-1 text-xs font-medium">
            <button
              type="button"
              onClick={() => setViewMode('cards')}
              class={`px-3 py-1.5 rounded-md transition cursor-pointer ${
                viewMode() === 'cards' ? 'bg-white text-indigo-700 shadow-xs' : 'text-slate-600'
              }`}
            >
              Card View
            </button>
            <button
              type="button"
              onClick={() => setViewMode('er')}
              class={`px-3 py-1.5 rounded-md transition cursor-pointer ${
                viewMode() === 'er' ? 'bg-white text-indigo-700 shadow-xs' : 'text-slate-600'
              }`}
            >
              Visual ER Diagram
            </button>
          </div>

          <Show when={viewMode() === 'cards'}>
            <input
              type="text"
              value={search()}
              onInput={(e) => setSearch(e.currentTarget.value)}
              placeholder="Filter tables or columns..."
              class="px-3.5 py-2 rounded-lg border border-slate-200 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
            />
          </Show>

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
        <Show when={viewMode() === 'cards'}>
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
        </Show>

        <Show when={viewMode() === 'er'}>
          <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-3">
            <div class="flex items-center justify-between text-xs text-slate-500">
              <span>Click any table node to highlight its foreign-key relationships.</span>
              <Show when={selectedTable()}>
                <button
                  type="button"
                  onClick={() => setSelectedTable(null)}
                  class="text-indigo-600 hover:underline font-medium cursor-pointer"
                >
                  Clear selection ({selectedTable()})
                </button>
              </Show>
            </div>

            <div class="overflow-x-auto">
              <svg viewBox="0 0 920 470" class="w-full min-w-[760px] h-auto select-none">
                <defs>
                  <marker
                    id="er-arrow"
                    markerWidth="8"
                    markerHeight="8"
                    refX="6"
                    refY="3"
                    orient="auto"
                  >
                    <path d="M0,0 L0,6 L6,3 z" fill="#6366f1" />
                  </marker>
                </defs>

                {/* Foreign Key Connector Lines */}
                <For each={relationships()}>
                  {(rel) => {
                    const active = () => isRelHighlighted(rel);
                    return (
                      <path
                        d={getEdgePath(rel)}
                        fill="none"
                        stroke={active() ? '#6366f1' : '#cbd5e1'}
                        stroke-width={active() ? 2.5 : 1.5}
                        stroke-dasharray={active() ? undefined : '4 4'}
                        opacity={active() ? 0.9 : 0.45}
                        marker-end="url(#er-arrow)"
                      />
                    );
                  }}
                </For>

                {/* Table Nodes */}
                <For each={tables()}>
                  {(table) => {
                    const pos = ER_POSITIONS[table.table_name] || { x: 40, y: 40 };
                    const boxHeight = BOX_HEADER + table.columns.length * 22 + 10;
                    const active = () => isTableConnected(table.table_name);
                    const isSel = () => selectedTable() === table.table_name;

                    return (
                      <g
                        transform={`translate(${pos.x}, ${pos.y})`}
                        class="cursor-pointer"
                        opacity={active() ? 1 : 0.35}
                        onClick={() =>
                          setSelectedTable((prev) =>
                            prev === table.table_name ? null : table.table_name
                          )
                        }
                      >
                        <rect
                          width={BOX_WIDTH}
                          height={boxHeight}
                          rx="10"
                          fill="#ffffff"
                          stroke={isSel() ? '#7c3aed' : '#cbd5e1'}
                          stroke-width={isSel() ? 2.5 : 1.5}
                        />
                        <rect
                          width={BOX_WIDTH}
                          height={BOX_HEADER}
                          rx="10"
                          fill={isSel() ? '#4f46e5' : '#f8fafc'}
                        />
                        <text
                          x="12"
                          y="22"
                          font-size="13"
                          font-weight="700"
                          fill={isSel() ? '#ffffff' : '#1e293b'}
                        >
                          {table.table_name}
                        </text>
                        <For each={table.columns}>
                          {(col, idx) => (
                            <g transform={`translate(12, ${BOX_HEADER + 18 + idx() * 22})`}>
                              <text font-size="11" font-family="monospace" fill="#334155">
                                {col.is_primary_key ? '🔑 ' : col.is_foreign_key ? '🔗 ' : '   '}
                                {col.name}
                              </text>
                              <text
                                x={BOX_WIDTH - 24}
                                text-anchor="end"
                                font-size="10"
                                fill="#94a3b8"
                              >
                                {col.data_type === 'character varying' ? 'varchar' : col.data_type}
                              </text>
                            </g>
                          )}
                        </For>
                      </g>
                    );
                  }}
                </For>
              </svg>
            </div>
          </section>
        </Show>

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
