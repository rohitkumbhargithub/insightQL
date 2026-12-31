import { Chart, registerables } from 'chart.js';
import { createEffect, onCleanup, Show } from 'solid-js';
import type { ChartConfig } from '../types/analytics';

Chart.register(...registerables);

interface AutoChartProps {
  config: ChartConfig;
  heightClass?: string;
  showDownload?: boolean;
}

const PALETTE = [
  'rgba(99, 102, 241, 0.85)',  // indigo-500
  'rgba(147, 51, 234, 0.85)',  // purple-600
  'rgba(59, 130, 246, 0.85)',  // blue-500
  'rgba(16, 185, 129, 0.85)',  // emerald-500
  'rgba(245, 158, 11, 0.85)',  // amber-500
  'rgba(236, 72, 153, 0.85)',  // pink-500
];

export default function AutoChart(props: AutoChartProps) {
  let canvasRef: HTMLCanvasElement | undefined;
  let chartInstance: Chart | undefined;

  createEffect(() => {
    const cfg = props.config;
    if (chartInstance) {
      chartInstance.destroy();
      chartInstance = undefined;
    }

    if (!canvasRef || !cfg || cfg.type === 'none' || !cfg.labels?.length || !cfg.datasets?.length) {
      return;
    }

    const isDoughnut = cfg.type === 'doughnut';
    const isLine = cfg.type === 'line';

    chartInstance = new Chart(canvasRef, {
      type: cfg.type,
      data: {
        labels: cfg.labels,
        datasets: cfg.datasets.map((ds, idx) => {
          const color = PALETTE[idx % PALETTE.length];
          return {
            label: ds.label,
            data: ds.data,
            backgroundColor: isDoughnut ? PALETTE : isLine ? 'rgba(99, 102, 241, 0.14)' : color,
            borderColor: isDoughnut ? '#ffffff' : color,
            borderWidth: 2,
            borderRadius: cfg.type === 'bar' ? 6 : 0,
            tension: isLine ? 0.35 : 0,
            fill: isLine,
          };
        }),
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: {
            display: isDoughnut || cfg.datasets.length > 1,
            position: 'bottom',
          },
          title: {
            display: Boolean(cfg.title),
            text: cfg.title || '',
            color: '#1e293b',
            font: { size: 14, weight: 'bold' },
            padding: { bottom: 12 },
          },
        },
        scales: isDoughnut
          ? undefined
          : {
              x: {
                grid: { display: false },
                ticks: { color: '#64748b', font: { size: 11 } },
              },
              y: {
                beginAtZero: true,
                grid: { color: '#f1f5f9' },
                ticks: { color: '#64748b', font: { size: 11 } },
              },
            },
      },
    });
  });

  onCleanup(() => {
    if (chartInstance) {
      chartInstance.destroy();
    }
  });

  const downloadPNG = () => {
    if (!canvasRef) return;
    const url = canvasRef.toDataURL('image/png');
    const link = document.createElement('a');
    link.href = url;
    link.download = 'insightql-chart.png';
    link.click();
  };

  return (
    <Show when={props.config && props.config.type !== 'none' && props.config.labels?.length}>
      <div class="space-y-2">
        <div class={`w-full ${props.heightClass || 'h-72'}`}>
          <canvas ref={canvasRef} />
        </div>
        <Show when={props.showDownload}>
          <div class="flex justify-end">
            <button
              type="button"
              onClick={downloadPNG}
              class="px-3 py-1 rounded-lg border border-slate-200 bg-white hover:bg-slate-50 text-xs font-medium text-slate-600 transition cursor-pointer"
            >
              Download PNG
            </button>
          </div>
        </Show>
      </div>
    </Show>
  );
}
