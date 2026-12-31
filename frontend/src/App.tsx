import { createSignal, For, onMount, Show } from 'solid-js';
import AIQueryWorkspace from './pages/AIQueryWorkspace';
import AnalyticsDashboard from './pages/AnalyticsDashboard';
import LoginPage from './pages/LoginPage';
import QueryHistory from './pages/QueryHistory';
import SchemaExplorer from './pages/SchemaExplorer';
import SettingsPage from './pages/SettingsPage';
import { clearAuthToken, fetchCurrentUser, fetchHealth, getAuthToken } from './services/api';
import type { User } from './types/analytics';
import type { HealthResponse } from './types/schema';

type NavTab = 'dashboard' | 'workspace' | 'schema' | 'history' | 'settings';

const NAV_ITEMS: { id: NavTab; label: string }[] = [
  { id: 'dashboard', label: 'Analytics Dashboard' },
  { id: 'workspace', label: 'AI Query Workspace' },
  { id: 'schema', label: 'Schema Explorer' },
  { id: 'history', label: 'Query History' },
  { id: 'settings', label: 'Settings' },
];

export default function App() {
  const [user, setUser] = createSignal<User | null>(null);
  const [authChecking, setAuthChecking] = createSignal(true);
  const [activeTab, setActiveTab] = createSignal<NavTab>('dashboard');
  const [health, setHealth] = createSignal<HealthResponse | null>(null);
  const [checkingHealth, setCheckingHealth] = createSignal(true);
  const [pendingQuestion, setPendingQuestion] = createSignal<string | undefined>(undefined);
  const [pendingSQL, setPendingSQL] = createSignal<string | undefined>(undefined);

  const checkHealth = async () => {
    setCheckingHealth(true);
    try {
      const h = await fetchHealth();
      setHealth(h);
    } catch {
      setHealth(null);
    } finally {
      setCheckingHealth(false);
    }
  };

  onMount(async () => {
    void checkHealth();
    const token = getAuthToken();
    if (token) {
      try {
        const me = await fetchCurrentUser();
        setUser(me);
      } catch {
        clearAuthToken();
        setUser(null);
      }
    }
    setAuthChecking(false);
  });

  const handleSignOut = () => {
    clearAuthToken();
    setUser(null);
    setActiveTab('dashboard');
  };

  const openWorkspaceWithQuestion = (question: string) => {
    setPendingSQL(undefined);
    setPendingQuestion(question);
    setActiveTab('workspace');
  };

  const openWorkspaceWithRerun = (question: string, sql: string) => {
    setPendingQuestion(question);
    setPendingSQL(sql);
    setActiveTab('workspace');
  };

  return (
    <Show
      when={!authChecking()}
      fallback={
        <div class="min-h-screen flex items-center justify-center bg-slate-50 text-sm text-slate-500">
          Loading InsightQL...
        </div>
      }
    >
      <Show
        when={user()}
        fallback={<LoginPage onAuthenticated={(u) => setUser(u)} />}
      >
        {(currentUser) => (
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
                  <For each={NAV_ITEMS}>
                    {(item) => (
                      <button
                        type="button"
                        onClick={() => setActiveTab(item.id)}
                        class={`w-full text-left px-3 py-2.5 rounded-lg transition cursor-pointer ${
                          activeTab() === item.id
                            ? 'bg-indigo-50 text-indigo-700 font-semibold'
                            : 'text-slate-600 hover:bg-slate-50 hover:text-slate-900'
                        }`}
                      >
                        {item.label}
                      </button>
                    )}
                  </For>
                </nav>
              </div>

              <div class="space-y-3">
                {/* User Profile Card */}
                <div class="p-3 rounded-xl bg-indigo-50/60 border border-indigo-100 text-xs flex items-center justify-between gap-2">
                  <div class="min-w-0">
                    <div class="font-semibold text-slate-800 truncate">{currentUser().name}</div>
                    <div class="text-[11px] text-slate-500 truncate">{currentUser().email}</div>
                  </div>
                  <button
                    type="button"
                    onClick={handleSignOut}
                    class="px-2 py-1 rounded-md bg-white border border-slate-200 hover:bg-slate-50 text-[11px] font-medium text-slate-700 shrink-0 cursor-pointer"
                  >
                    Sign Out
                  </button>
                </div>

                {/* Backend Connection Card */}
                <div class="p-3 rounded-xl bg-slate-50 border border-slate-200 text-xs space-y-1.5">
                  <div class="flex items-center justify-between">
                    <span class="font-semibold text-slate-700">Backend Connection</span>
                    <button
                      type="button"
                      onClick={() => void checkHealth()}
                      class="text-[11px] text-indigo-600 hover:underline cursor-pointer"
                    >
                      Retry
                    </button>
                  </div>
                  <Show
                    when={health()}
                    fallback={
                      <div class="flex items-center gap-2 text-rose-600">
                        <span class="w-2 h-2 rounded-full bg-rose-500" />
                        <span>{checkingHealth() ? 'Checking...' : 'Disconnected'}</span>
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
              </div>
            </aside>

            {/* Main Content */}
            <main class="flex-1 p-8 max-w-6xl overflow-y-auto">
              <Show when={activeTab() === 'dashboard'}>
                <AnalyticsDashboard onAskQuestion={openWorkspaceWithQuestion} />
              </Show>
              <Show when={activeTab() === 'workspace'}>
                <AIQueryWorkspace
                  initialQuestion={pendingQuestion()}
                  initialSQL={pendingSQL()}
                  onConsumedInitial={() => {
                    setPendingQuestion(undefined);
                    setPendingSQL(undefined);
                  }}
                />
              </Show>
              <Show when={activeTab() === 'schema'}>
                <SchemaExplorer />
              </Show>
              <Show when={activeTab() === 'history'}>
                <QueryHistory onRerun={openWorkspaceWithRerun} />
              </Show>
              <Show when={activeTab() === 'settings'}>
                <SettingsPage />
              </Show>
            </main>
          </div>
        )}
      </Show>
    </Show>
  );
}
