import { createEffect, createSignal, For, on, Show } from 'solid-js';
import { fetchRelationships, fetchSchema, fetchSemanticMetrics } from '../services/api';
import type { SemanticMetric } from '../types/analytics';
import type { ColumnInfo, Relationship, TableSchema } from '../types/schema';

interface SchemaExplorerProps {
  dbVersion?: number;
}

const BOX_WIDTH = 280;
const BOX_HEADER = 34;
const ROW_H = 22;
const MAX_ER_COLS = 10;
const GRID_COLS = 3;
const GAP_X = 64;
const GAP_Y = 44;
const PAD = 32;

function shortType(dtype: string): string {
  switch (dtype) {
    case 'character varying':
      return 'varchar';
    case 'timestamp with time zone':
      return 'timestamptz';
    case 'timestamp without time zone':
      return 'timestamp';
    case 'double precision':
      return 'float8';
    default:
      return dtype.length > 14 ? dtype.slice(0, 13) + '…' : dtype;
  }
}

function shortName(name: string): string {
  return name.length > 20 ? name.slice(0, 19) + '…' : name;
}

function sortColumnsForER(cols: ColumnInfo[]): ColumnInfo[] {
  return [...cols].sort((a, b) => {
    const scoreA = (a.is_primary_key ? 2 : 0) + (a.is_foreign_key ? 1 : 0);
    const scoreB = (b.is_primary_key ? 2 : 0) + (b.is_foreign_key ? 1 : 0);
    return scoreB - scoreA;
  });
}

function nodeHeight(table: TableSchema, isExpanded: boolean): number {
  const total = table.columns.length;
  const shown = isExpanded ? total : Math.min(total, MAX_ER_COLS);
  const extra = total > MAX_ER_COLS ? 22 : 0;
  return BOX_HEADER + shown * ROW_H + extra + 12;
}

export default function SchemaExplorer(props: SchemaExplorerProps) {
  const [tables, setTables] = createSignal<TableSchema[]>([]);
  const [relationships, setRelationships] = createSignal<Relationship[]>([]);
  const [metrics, setMetrics] = createSignal<SemanticMetric[]>([]);
  const [search, setSearch] = createSignal('');
  const [viewMode, setViewMode] = createSignal<'cards' | 'er' | 'metrics'>('cards');
  const [connectedOnly, setConnectedOnly] = createSignal(false);
  const [selectedTable, setSelectedTable] = createSignal<string | null>(null);
  const [expandedTables, setExpandedTables] = createSignal<Record<string, boolean>>({});
  const [loading, setLoading] = createSignal(true);
  const [error, setError] = createSignal<string | null>(null);

  const loadSchema = async () => {
    setLoading(true);
    setError(null);
    setSelectedTable(null);
    try {
      const [schemaData, relData, metricData] = await Promise.all([
        fetchSchema(),
        fetchRelationships(),
        fetchSemanticMetrics(),
      ]);
      setTables(schemaData);
      setRelationships(relData);
      setMetrics(metricData);
      // For large schemas with FKs, default to showing FK-connected tables cleanly
      setConnectedOnly(schemaData.length > 15 && relData.length > 0);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unable to load schema');
    } finally {
      setLoading(false);
    }
  };

  createEffect(
    on(
      () => props.dbVersion,
      () => {
        void loadSchema();
      }
    )
  );

  const filteredTables = () => {
    const q = search().trim().toLowerCase();
    let list = tables();
    if (viewMode() === 'er' && connectedOnly() && relationships().length > 0) {
      const relSet = new Set<string>();
      for (const r of relationships()) {
        relSet.add(r.source_table);
        relSet.add(r.target_table);
      }
      list = list.filter((t) => relSet.has(t.table_name));
    }
    if (!q) return list;
    return list.filter(
      (t) =>
        t.table_name.toLowerCase().includes(q) ||
        t.columns.some((c) => c.name.toLowerCase().includes(q))
    );
  };

  const erLayout = () => {
    const list = filteredTables();
    const expanded = expandedTables();
    const positions: Record<string, { x: number; y: number; h: number }> = {};
    let currentY = PAD;
    let maxRowWidth = PAD * 2 + BOX_WIDTH;

    for (let i = 0; i < list.length; i += GRID_COLS) {
      const rowTables = list.slice(i, i + GRID_COLS);
      let rowMaxH = 0;
      rowTables.forEach((tbl, colIdx) => {
        const h = nodeHeight(tbl, Boolean(expanded[tbl.table_name]));
        const x = PAD + colIdx * (BOX_WIDTH + GAP_X);
        positions[tbl.table_name] = { x, y: currentY, h };
        if (h > rowMaxH) rowMaxH = h;
        const rightEdge = x + BOX_WIDTH + PAD;
        if (rightEdge > maxRowWidth) maxRowWidth = rightEdge;
      });
      currentY += rowMaxH + GAP_Y;
    }

    return {
      positions,
      width: Math.max(920, maxRowWidth),
      height: Math.max(420, currentY),
    };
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

  const getEdgePath = (rel: Relationship, positions: Record<string, { x: number; y: number; h: number }>) => {
    const src = positions[rel.source_table];
    const tgt = positions[rel.target_table];
    if (!src || !tgt) return '';

    const x1 = src.x + BOX_WIDTH / 2;
    const y1 = src.y + BOX_HEADER + 14;
    const x2 = tgt.x + BOX_WIDTH / 2;
    const y2 = tgt.y + BOX_HEADER + 14;
    const mx = (x1 + x2) / 2;
    return `M ${x1} ${y1} C ${mx} ${y1}, ${mx} ${y2}, ${x2} ${y2}`;
  };

  return (
    <div class="space-y-6">
      <header class="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h2 class="text-2xl font-bold text-slate-900">Database Schema Explorer</h2>
          <p class="text-sm text-slate-500 mt-1">
            {tables().length} tables · {relationships().length} foreign keys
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
            <button
              type="button"
              onClick={() => setViewMode('metrics')}
              class={`px-3 py-1.5 rounded-md transition cursor-pointer ${
                viewMode() === 'metrics' ? 'bg-white text-indigo-700 shadow-xs' : 'text-slate-600'
              }`}
            >
              Semantic Metrics
            </button>
          </div>

          <Show when={viewMode() !== 'metrics'}>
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
                  <div class="divide-y divide-slate-100 max-h-72 overflow-y-auto">
                    <For each={table.columns}>
                      {(col) => (
                        <div class="px-4 py-2 flex items-center justify-between text-sm gap-2">
                          <div class="flex items-center gap-2 min-w-0">
                            <span class="font-mono text-slate-800 truncate">{col.name}</span>
                            <Show when={col.is_primary_key}>
                              <span class="px-1.5 py-0.5 text-[10px] font-semibold rounded bg-purple-100 text-purple-700 shrink-0">
                                PK
                              </span>
                            </Show>
                            <Show when={col.is_foreign_key}>
                              <span class="px-1.5 py-0.5 text-[10px] font-semibold rounded bg-blue-100 text-blue-700 shrink-0">
                                FK
                              </span>
                            </Show>
                          </div>
                          <span class="text-xs font-mono text-slate-500 shrink-0">{shortType(col.data_type)}</span>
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
            <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-slate-500">
              <span>
                Showing {filteredTables().length} of {tables().length} tables. Click any table node to highlight its relationships.
              </span>
              <div class="flex items-center gap-3">
                <Show when={relationships().length > 0}>
                  <label class="flex items-center gap-1.5 cursor-pointer text-slate-700 font-medium">
                    <input
                      type="checkbox"
                      checked={connectedOnly()}
                      onChange={(e) => setConnectedOnly(e.currentTarget.checked)}
                      class="rounded border-slate-300 text-indigo-600"
                    />
                    FK-connected tables only
                  </label>
                </Show>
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
            </div>

            <div class="overflow-auto max-h-[640px] border border-slate-100 rounded-lg bg-slate-50/40">
              <svg
                viewBox={`0 0 ${erLayout().width} ${erLayout().height}`}
                style={{ width: `${erLayout().width}px`, height: `${erLayout().height}px` }}
                class="select-none"
              >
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
                    const path = () => getEdgePath(rel, erLayout().positions);
                    const active = () => isRelHighlighted(rel);
                    return (
                      <Show when={path() !== ''}>
                        <path
                          d={path()}
                          fill="none"
                          stroke={active() ? '#6366f1' : '#cbd5e1'}
                          stroke-width={active() ? 2.2 : 1.2}
                          stroke-dasharray={active() ? undefined : '4 4'}
                          opacity={active() ? 0.85 : 0.4}
                          marker-end="url(#er-arrow)"
                        />
                      </Show>
                    );
                  }}
                </For>

                {/* Table Nodes */}
                <For each={filteredTables()}>
                  {(table) => {
                    const pos = () => erLayout().positions[table.table_name] || { x: PAD, y: PAD, h: 120 };
                    const active = () => isTableConnected(table.table_name);
                    const isSel = () => selectedTable() === table.table_name;
                    const isExp = () => Boolean(expandedTables()[table.table_name]);
                    const hasMore = () => table.columns.length > MAX_ER_COLS;
                    const sortedCols = () => {
                      const all = sortColumnsForER(table.columns);
                      return isExp() ? all : all.slice(0, MAX_ER_COLS);
                    };
                    const extraCount = () => Math.max(0, table.columns.length - MAX_ER_COLS);

                    return (
                      <g
                        transform={`translate(${pos().x}, ${pos().y})`}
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
                          height={pos().h}
                          rx="10"
                          fill="#ffffff"
                          stroke={isSel() ? '#7c3aed' : '#cbd5e1'}
                          stroke-width={isSel() ? 2.5 : 1.5}
                        />
                        <rect
                          width={BOX_WIDTH}
                          height={BOX_HEADER}
                          rx="10"
                          fill={isSel() ? '#4f46e5' : '#f1f5f9'}
                        />
                        <text
                          x="12"
                          y="22"
                          font-size="12.5"
                          font-weight="700"
                          fill={isSel() ? '#ffffff' : '#1e293b'}
                        >
                          {shortName(table.table_name)}
                        </text>
                        <text
                          x={BOX_WIDTH - 12}
                          y="22"
                          text-anchor="end"
                          font-size="10"
                          fill={isSel() ? '#e0e7ff' : '#64748b'}
                        >
                          {table.columns.length} cols
                        </text>
                        <For each={sortedCols()}>
                          {(col, idx) => (
                            <g transform={`translate(12, ${BOX_HEADER + 18 + idx() * ROW_H})`}>
                              <text font-size="11" font-family="monospace" fill="#334155">
                                {col.is_primary_key ? 'PK ' : col.is_foreign_key ? 'FK ' : '   '}
                                {shortName(col.name)}
                              </text>
                              <text
                                x={BOX_WIDTH - 24}
                                text-anchor="end"
                                font-size="10"
                                fill="#94a3b8"
                              >
                                {shortType(col.data_type)}
                              </text>
                            </g>
                          )}
                        </For>
                        <Show when={hasMore()}>
                          <text
                            x="12"
                            y={pos().h - 10}
                            font-size="10.5"
                            font-weight="600"
                            fill="#4f46e5"
                            class="cursor-pointer hover:underline"
                            onClick={(e) => {
                              e.stopPropagation();
                              setExpandedTables((prev) => ({
                                ...prev,
                                [table.table_name]: !prev[table.table_name],
                              }));
                            }}
                          >
                            {isExp() ? '▲ Show less' : `+ ${extraCount()} more columns… (click to expand)`}
                          </text>
                        </Show>
                      </g>
                    );
                  }}
                </For>
              </svg>
            </div>
          </section>
        </Show>

        <Show when={viewMode() === 'metrics'}>
          <section class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <For each={metrics()}>
              {(m) => (
                <div class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-2">
                  <div class="flex items-center justify-between gap-2">
                    <h3 class="text-sm font-semibold text-slate-900">{m.display_name}</h3>
                    <span class="px-2 py-0.5 rounded bg-indigo-50 text-indigo-700 font-mono text-[11px]">
                      {m.table} · {m.unit}
                    </span>
                  </div>
                  <p class="text-xs text-slate-600">{m.description}</p>
                  <pre class="p-2.5 rounded-lg bg-slate-900 text-indigo-100 font-mono text-xs overflow-x-auto">
                    {m.sql_formula}
                  </pre>
                </div>
              )}
            </For>
          </section>
        </Show>

        <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs">
          <h3 class="text-base font-semibold text-slate-800 mb-3">Foreign Key Relationships</h3>
          <Show
            when={relationships().length > 0}
            fallback={
              <p class="text-xs text-slate-500">No foreign key constraints found in public schema.</p>
            }
          >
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
          </Show>
        </section>
      </Show>
    </div>
  );
}
