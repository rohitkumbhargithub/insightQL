import { For, Show } from 'solid-js';

interface ResultsTableProps {
  columns: string[];
  rows: Record<string, unknown>[];
  filename?: string;
}

export default function ResultsTable(props: ResultsTableProps) {
  const exportCSV = () => {
    if (!props.columns.length || !props.rows.length) return;

    const escapeCell = (val: unknown) => {
      const str = val === null || val === undefined ? '' : String(val);
      if (str.includes(',') || str.includes('"') || str.includes('\n')) {
        return `"${str.replace(/"/g, '""')}"`;
      }
      return str;
    };

    const header = props.columns.map(escapeCell).join(',');
    const body = props.rows
      .map((row) => props.columns.map((col) => escapeCell(row[col])).join(','))
      .join('\n');

    const blob = new Blob([`${header}\n${body}`], { type: 'text/csv;charset=utf-8;' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = props.filename || 'insightql-results.csv';
    link.click();
    URL.revokeObjectURL(url);
  };

  return (
    <div class="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
      <div class="px-4 py-3 bg-slate-50 border-b border-slate-200 flex items-center justify-between">
        <span class="text-sm font-semibold text-slate-800">
          Query Results ({props.rows.length} rows)
        </span>
        <Show when={props.rows.length > 0}>
          <button
            type="button"
            onClick={exportCSV}
            class="px-3 py-1.5 rounded-lg border border-slate-200 bg-white hover:bg-slate-50 text-xs font-medium text-slate-700 transition cursor-pointer"
          >
            Export CSV
          </button>
        </Show>
      </div>

      <Show
        when={props.rows.length > 0}
        fallback={
          <div class="p-6 text-center text-sm text-slate-500">
            Query executed successfully and returned 0 rows.
          </div>
        }
      >
        <div class="overflow-x-auto max-h-96">
          <table class="min-w-full divide-y divide-slate-200 text-sm">
            <thead class="bg-slate-50 sticky top-0">
              <tr>
                <For each={props.columns}>
                  {(col) => (
                    <th class="px-4 py-2.5 text-left text-xs font-semibold text-slate-600 uppercase tracking-wider whitespace-nowrap">
                      {col}
                    </th>
                  )}
                </For>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100 bg-white">
              <For each={props.rows}>
                {(row) => (
                  <tr class="hover:bg-slate-50/70">
                    <For each={props.columns}>
                      {(col) => (
                        <td class="px-4 py-2.5 text-slate-700 font-mono text-xs whitespace-nowrap">
                          {row[col] === null || row[col] === undefined ? '—' : String(row[col])}
                        </td>
                      )}
                    </For>
                  </tr>
                )}
              </For>
            </tbody>
          </table>
        </div>
      </Show>
    </div>
  );
}
