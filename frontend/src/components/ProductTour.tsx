import { createEffect, createSignal, For, onCleanup, Show } from 'solid-js';

export type TourTab = 'dashboard' | 'workspace' | 'schema' | 'history' | 'reports' | 'settings';

interface TourStep {
  title: string;
  badge: string;
  tab: TourTab;
  targetSelector: string;
  description: string;
  highlights: string[];
}

const TOUR_STEPS: TourStep[] = [
  {
    title: 'Analytics Dashboard',
    badge: 'Tab 1',
    tab: 'dashboard',
    targetSelector: '[data-tour="nav-dashboard"]',
    description:
      'Your home overview. View live KPIs, automated anomaly alerts (>= 20% revenue swings), and custom AI charts pinned from the Workspace.',
    highlights: [
      'Ask a quick plain-English question from the top bar.',
      'Adapts automatically to insightql_demo or custom DBs like metalman.',
    ],
  },
  {
    title: 'AI Query Workspace',
    badge: 'Tab 2 · Core AI',
    tab: 'workspace',
    targetSelector: '[data-tour="nav-workspace"]',
    description:
      'Ask questions in plain English and watch the AI agent stream its steps live (inspect_schema → validate_sql → execute_query).',
    highlights: [
      'Refine Query bar lets you ask follow-ups like "Filter to Europe only".',
      'Inspect Query Plan (EXPLAIN), export CSV/PNG, or Pin to Dashboard.',
    ],
  },
  {
    title: 'Schema Explorer',
    badge: 'Tab 3 · Database',
    tab: 'schema',
    targetSelector: '[data-tour="nav-schema"]',
    description:
      'Explore all discovered tables, primary/foreign keys, the interactive Visual ER Diagram, and Governed Semantic Metrics.',
    highlights: [
      'Click any table node in Visual ER Diagram to highlight its FK links.',
      'Semantic Metrics tab shows official KPI SQL formulas.',
    ],
  },
  {
    title: 'Query History',
    badge: 'Tab 4 · Audit',
    tab: 'history',
    targetSelector: '[data-tour="nav-history"]',
    description:
      'Audit log of every AI-generated and manual SQL query for your account, including blocked unsafe queries and execution times.',
    highlights: [
      'Click Re-run on any past query to load and execute it in the Workspace.',
      'Clear your history anytime with one click.',
    ],
  },
  {
    title: 'Settings & Connections',
    badge: 'Tab 5 · Security',
    tab: 'settings',
    targetSelector: '[data-tour="nav-settings"]',
    description:
      'Save multiple PostgreSQL database URLs and Gemini/OpenAI API keys encrypted with AES-256-GCM in PostgreSQL.',
    highlights: [
      'Switch between Gemini and OpenAI or adjust timeouts & max rows.',
      'Test & add new databases without restarting the server.',
    ],
  },
  {
    title: 'Active Database Switcher',
    badge: '1-Click Switch',
    tab: 'dashboard',
    targetSelector: '[data-tour="nav-db-switcher"]',
    description:
      'Switch between your saved databases (like insightql_demo and metalman) from anywhere — all tabs refresh immediately.',
    highlights: [
      'Schema Explorer & SQL Validator auto-discover the selected DB.',
      'Quota-safe Demo Fallback keeps live demos working anytime.',
    ],
  },
];

interface ProductTourProps {
  open: boolean;
  onNavigateTab: (tab: TourTab) => void;
  onClose: (goToWorkspace?: boolean) => void;
}

export default function ProductTour(props: ProductTourProps) {
  const [stepIdx, setStepIdx] = createSignal(0);
  const [rect, setRect] = createSignal<{ top: number; left: number; width: number; height: number } | null>(null);

  const currentStep = () => TOUR_STEPS[stepIdx()] || TOUR_STEPS[0];
  const isLast = () => stepIdx() === TOUR_STEPS.length - 1;

  const measureTarget = () => {
    if (!props.open) return;
    const el = document.querySelector(currentStep().targetSelector);
    if (!el) {
      setRect(null);
      return;
    }
    const r = el.getBoundingClientRect();
    setRect({ top: r.top, left: r.left, width: r.width, height: r.height });
  };

  createEffect(() => {
    if (!props.open) return;
    // Ensure background tab matches current step when tour opens or changes
    props.onNavigateTab(currentStep().tab);
    requestAnimationFrame(measureTarget);
    const onResize = () => measureTarget();
    window.addEventListener('resize', onResize);
    onCleanup(() => window.removeEventListener('resize', onResize));
  });

  const goToStep = (nextIdx: number) => {
    const clamped = Math.max(0, Math.min(TOUR_STEPS.length - 1, nextIdx));
    setStepIdx(clamped);
    props.onNavigateTab(TOUR_STEPS[clamped].tab);
  };

  const handleClose = (goToWorkspace = false) => {
    setStepIdx(0);
    props.onClose(goToWorkspace);
  };

  const popoverStyle = () => {
    const r = rect();
    if (!r) {
      return { top: '100px', left: '280px' };
    }
    const cardHeight = 390;
    const maxTop = Math.max(16, window.innerHeight - cardHeight - 16);
    const clampedTop = Math.max(16, Math.min(maxTop, r.top - 24));
    return {
      top: `${clampedTop}px`,
      left: `${r.left + r.width + 36}px`,
    };
  };

  const arrowTopOffset = () => {
    const r = rect();
    if (!r) return 28;
    const cardTop = parseFloat(popoverStyle().top);
    const targetCenterY = r.top + r.height / 2;
    return Math.max(16, Math.min(340, targetCenterY - cardTop - 14));
  };

  return (
    <Show when={props.open}>
      <div class="fixed inset-0 z-50 pointer-events-auto">
        {/* Subtle click-blocking backdrop without heavy blur so the real page stays readable */}
        <div
          class="absolute inset-0 bg-slate-900/20"
          onClick={() => handleClose(false)}
        />

        {/* Spotlight Ring over the Active Sidebar Tab */}
        <Show when={rect()}>
          {(r) => (
            <div
              class="fixed pointer-events-none rounded-xl border-2 border-indigo-600 bg-indigo-500/10 shadow-[0_0_0_9999px_rgba(15,23,42,0.2)] transition-all duration-300 ease-out"
              style={{
                top: `${r().top - 3}px`,
                left: `${r().left - 3}px`,
                width: `${r().width + 6}px`,
                height: `${r().height + 6}px`,
              }}
            >
              <span class="absolute inset-0 rounded-xl border-2 border-indigo-400 animate-ping opacity-30" />
            </div>
          )}
        </Show>

        {/* Positioned Tour Card with Animated Pointing Arrow */}
        <div
          class="fixed w-[380px] max-w-[calc(100vw-320px)] max-h-[calc(100vh-32px)] overflow-y-auto bg-white rounded-2xl border border-indigo-200 shadow-2xl transition-all duration-300 ease-out animate-tour-card"
          style={popoverStyle()}
        >
          {/* Animated left-pointing SVG arrow */}
          <div
            class="absolute -left-9 w-8 h-7 flex items-center justify-center pointer-events-none animate-tour-arrow"
            style={{ top: `${arrowTopOffset()}px` }}
          >
            <svg viewBox="0 0 36 24" class="w-8 h-6 drop-shadow-sm">
              <path
                d="M34 12 H6 M14 4 L4 12 L14 20"
                fill="none"
                stroke="#4f46e5"
                stroke-width="3.2"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
            </svg>
          </div>

          <div class="px-5 py-3.5 bg-gradient-to-r from-indigo-600 to-purple-600 text-white rounded-t-2xl flex items-center justify-between">
            <div class="flex items-center gap-2">
              <span class="px-2 py-0.5 rounded-full bg-white/20 text-[11px] font-semibold">
                {stepIdx() + 1} / {TOUR_STEPS.length}
              </span>
              <span class="text-xs font-medium text-indigo-100">{currentStep().badge}</span>
            </div>
            <button
              type="button"
              onClick={() => handleClose(false)}
              class="text-xs text-indigo-100 hover:text-white font-medium cursor-pointer"
            >
              Skip
            </button>
          </div>

          <div class="p-5 space-y-3">
            <h3 class="text-lg font-bold text-slate-900">{currentStep().title}</h3>
            <p class="text-xs text-slate-600 leading-relaxed">{currentStep().description}</p>

            <ul class="space-y-1.5 bg-slate-50 rounded-xl border border-slate-100 p-3">
              <For each={currentStep().highlights}>
                {(item) => (
                  <li class="flex items-start gap-2 text-xs text-slate-700">
                    <span class="w-4 h-4 rounded-full bg-indigo-100 text-indigo-700 font-bold flex items-center justify-center shrink-0 mt-0.5 text-[10px]">
                      ✓
                    </span>
                    <span>{item}</span>
                  </li>
                )}
              </For>
            </ul>

            <div class="flex items-center justify-center gap-1.5 pt-1">
              <For each={TOUR_STEPS}>
                {(_, idx) => (
                  <button
                    type="button"
                    onClick={() => goToStep(idx())}
                    aria-label={`Go to step ${idx() + 1}`}
                    class={`h-1.5 rounded-full transition-all cursor-pointer ${
                      idx() === stepIdx() ? 'w-5 bg-indigo-600' : 'w-1.5 bg-slate-200 hover:bg-slate-300'
                    }`}
                  />
                )}
              </For>
            </div>
          </div>

          <div class="px-5 py-3 bg-slate-50 border-t border-slate-200 rounded-b-2xl flex items-center justify-between">
            <button
              type="button"
              disabled={stepIdx() === 0}
              onClick={() => goToStep(stepIdx() - 1)}
              class="px-3.5 py-1.5 rounded-lg border border-slate-200 bg-white hover:bg-slate-50 disabled:opacity-40 text-xs font-medium text-slate-700 transition cursor-pointer"
            >
              Back
            </button>

            <Show
              when={!isLast()}
              fallback={
                <button
                  type="button"
                  onClick={() => handleClose(true)}
                  class="px-4 py-1.5 rounded-lg bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-700 hover:to-purple-700 text-white text-xs font-semibold transition cursor-pointer"
                >
                  Try AI Workspace →
                </button>
              }
            >
              <button
                type="button"
                onClick={() => goToStep(stepIdx() + 1)}
                class="px-4 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-700 text-white text-xs font-semibold transition cursor-pointer"
              >
                Next →
              </button>
            </Show>
          </div>
        </div>
      </div>
    </Show>
  );
}
