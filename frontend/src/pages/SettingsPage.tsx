import axios from 'axios';
import { createSignal, For, onMount, Show } from 'solid-js';
import {
  activateDatabase,
  addDatabase,
  deleteDatabase,
  fetchAdminUsers,
  fetchDatabases,
  fetchHealth,
  fetchSettings,
  updateSettings,
  updateUserRole,
} from '../services/api';
import type { SavedDatabase, SettingsInfo, User } from '../types/analytics';
import type { HealthResponse } from '../types/schema';

interface SettingsPageProps {
  userRole: string;
  onDatabaseChanged?: () => void;
}

export default function SettingsPage(props: SettingsPageProps) {
  const [settings, setSettings] = createSignal<SettingsInfo | null>(null);
  const [health, setHealth] = createSignal<HealthResponse | null>(null);
  const [databases, setDatabases] = createSignal<SavedDatabase[]>([]);
  const [users, setUsers] = createSignal<User[]>([]);
  const isAdmin = () => props.userRole === 'admin';
  const [newLabel, setNewLabel] = createSignal('');
  const [newDbUrl, setNewDbUrl] = createSignal('');
  const [addingDb, setAddingDb] = createSignal(false);

  const [aiProvider, setAiProvider] = createSignal('gemini');
  const [aiModel, setAiModel] = createSignal('gemini-3.5-flash-lite');
  const [timeoutMs, setTimeoutMs] = createSignal(5000);
  const [maxRows, setMaxRows] = createSignal(500);
  const [geminiApiKey, setGeminiApiKey] = createSignal('');
  const [openAIKey, setOpenAIKey] = createSignal('');
  const [saving, setSaving] = createSignal(false);
  const [savedMsg, setSavedMsg] = createSignal<string | null>(null);
  const [error, setError] = createSignal<string | null>(null);

  const extractErr = (err: unknown) => {
    if (axios.isAxiosError(err)) {
      const data = err.response?.data as { error?: string } | undefined;
      if (data?.error) return data.error;
    }
    return err instanceof Error ? err.message : 'Request failed';
  };

  onMount(async () => {
    try {
      const [s, h, dbs] = await Promise.all([fetchSettings(), fetchHealth(), fetchDatabases()]);
      setSettings(s);
      setHealth(h);
      setDatabases(dbs);
      setAiProvider(s.ai_provider);
      setAiModel(s.ai_model);
      setTimeoutMs(s.query_timeout_ms);
      setMaxRows(s.max_query_rows);
      if (isAdmin()) {
        const userList = await fetchAdminUsers();
        setUsers(userList);
      }
    } catch (err) {
      setError(extractErr(err));
    }
  });

  const handleRoleChange = async (userId: number, nextRole: 'admin' | 'viewer') => {
    setError(null);
    setSavedMsg(null);
    try {
      const updated = await updateUserRole(userId, nextRole);
      setUsers((prev) => prev.map((u) => (u.id === userId ? updated : u)));
      setSavedMsg(`Updated ${updated.email} role to ${updated.role}`);
    } catch (err) {
      setError(extractErr(err));
    }
  };

  const handleAddDatabase = async (e: Event) => {
    e.preventDefault();
    if (!newDbUrl().trim()) return;
    setAddingDb(true);
    setError(null);
    setSavedMsg(null);
    try {
      const updatedList = await addDatabase(newLabel().trim(), newDbUrl().trim());
      setDatabases(updatedList);
      setNewLabel('');
      setNewDbUrl('');
      const [s, h] = await Promise.all([fetchSettings(), fetchHealth()]);
      setSettings(s);
      setHealth(h);
      props.onDatabaseChanged?.();
      setSavedMsg(`Database "${s.database_name}" encrypted, saved, and activated!`);
    } catch (err) {
      setError(extractErr(err));
    } finally {
      setAddingDb(false);
    }
  };

  const handleActivateDatabase = async (id: number) => {
    setError(null);
    setSavedMsg(null);
    try {
      const updatedList = await activateDatabase(id);
      setDatabases(updatedList);
      const [s, h] = await Promise.all([fetchSettings(), fetchHealth()]);
      setSettings(s);
      setHealth(h);
      props.onDatabaseChanged?.();
      setSavedMsg(`Switched active database to "${s.database_name}"`);
    } catch (err) {
      setError(extractErr(err));
    }
  };

  const handleDeleteDatabase = async (id: number) => {
    setError(null);
    try {
      const updatedList = await deleteDatabase(id);
      setDatabases(updatedList);
    } catch (err) {
      setError(extractErr(err));
    }
  };

  const handleSaveSettings = async (e: Event) => {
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
        ...(geminiApiKey().trim() ? { gemini_api_key: geminiApiKey().trim() } : {}),
        ...(openAIKey().trim() ? { openai_api_key: openAIKey().trim() } : {}),
      });
      setSettings(updated);
      setGeminiApiKey('');
      setOpenAIKey('');
      setSavedMsg('AI & guardrail settings saved & encrypted!');
    } catch (err) {
      setError(extractErr(err));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div class="space-y-6 max-w-3xl">
      <header>
        <h2 class="text-2xl font-bold text-slate-900">Settings & Connections</h2>
        <p class="text-sm text-slate-500 mt-1">
          Save multiple PostgreSQL databases (like <code class="font-mono text-indigo-700">metalman</code>) and AI keys encrypted with AES-256-GCM.
        </p>
      </header>

      <Show when={!isAdmin()}>
        <div class="p-4 rounded-xl bg-amber-50 border border-amber-200 text-amber-800 text-xs">
          <strong>Viewer Mode:</strong> Settings, Database Connections, and User Roles are read-only. Sign in as an <strong>Admin</strong> to make changes.
        </div>
      </Show>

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

      {/* Saved Databases Manager */}
      <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-semibold text-slate-800">Saved Database Connections</h3>
          <span class="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-700 text-[11px] font-semibold">
            {health()?.database || 'connected'} · {settings()?.database_name || 'insightql_demo'}
          </span>
        </div>

        <div class="space-y-2">
          <For each={databases()}>
            {(db) => (
              <div
                class={`p-3 rounded-lg border flex flex-wrap items-center justify-between gap-3 text-xs ${
                  db.is_active ? 'bg-indigo-50/60 border-indigo-200' : 'bg-slate-50 border-slate-200'
                }`}
              >
                <div class="space-y-0.5 min-w-0">
                  <div class="flex items-center gap-2">
                    <span class="font-semibold text-slate-800">{db.label}</span>
                    <span class="px-1.5 py-0.5 rounded bg-white border border-slate-200 font-mono text-[10px] text-slate-600">
                      {db.database_name}
                    </span>
                    <Show when={db.is_active}>
                      <span class="px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-700 font-semibold text-[10px]">
                        Active
                      </span>
                    </Show>
                  </div>
                  <div class="font-mono text-[11px] text-slate-500 truncate">{db.masked_url}</div>
                </div>

                <div class="flex items-center gap-2">
                  <Show when={!db.is_active && isAdmin()}>
                    <button
                      type="button"
                      onClick={() => void handleActivateDatabase(db.id)}
                      class="px-3 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-700 text-white font-medium transition cursor-pointer"
                    >
                      Use Database
                    </button>
                    <button
                      type="button"
                      onClick={() => void handleDeleteDatabase(db.id)}
                      class="px-2.5 py-1.5 rounded-lg border border-rose-200 text-rose-600 hover:bg-rose-50 transition cursor-pointer"
                    >
                      Remove
                    </button>
                  </Show>
                </div>
              </div>
            )}
          </For>
        </div>

        {/* Add New Database Form (Admin Only) */}
        <Show when={isAdmin()}>
          <form onSubmit={(e) => void handleAddDatabase(e)} class="pt-3 border-t border-slate-100 space-y-3">
            <h4 class="text-xs font-semibold text-slate-700">Add New Database Connection</h4>
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <input
                type="text"
                value={newLabel()}
                onInput={(e) => setNewLabel(e.currentTarget.value)}
                placeholder="Label (e.g., Metalman Prod)"
                class="px-3 py-2 rounded-lg border border-slate-200 text-xs focus:outline-none focus:ring-2 focus:ring-indigo-500"
              />
              <input
                type="password"
                required
                value={newDbUrl()}
                onInput={(e) => setNewDbUrl(e.currentTarget.value)}
                placeholder="postgres://postgres:pass@localhost:5432/metalman?sslmode=disable"
                class="sm:col-span-2 px-3 py-2 rounded-lg border border-slate-200 font-mono text-xs focus:outline-none focus:ring-2 focus:ring-indigo-500"
              />
            </div>
            <div class="flex justify-end">
              <button
                type="submit"
                disabled={addingDb()}
                class="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-700 disabled:opacity-50 text-white text-xs font-medium transition cursor-pointer"
              >
                {addingDb() ? 'Testing & Saving...' : 'Test, Encrypt & Add Database'}
              </button>
            </div>
          </form>
        </Show>
      </section>

      {/* User Role Management (Admin Only) */}
      <Show when={isAdmin() && users().length > 0}>
        <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-3">
          <h3 class="text-sm font-semibold text-slate-800">User Role Management (RBAC)</h3>
          <div class="divide-y divide-slate-100">
            <For each={users()}>
              {(u) => (
                <div class="py-2.5 flex items-center justify-between gap-3 text-xs">
                  <div>
                    <span class="font-semibold text-slate-800">{u.name}</span>
                    <span class="text-slate-500 ml-2">{u.email}</span>
                  </div>
                  <select
                    value={u.role}
                    onChange={(e) => void handleRoleChange(u.id, e.currentTarget.value as 'admin' | 'viewer')}
                    class="px-2.5 py-1 rounded-lg border border-slate-200 bg-white font-medium text-slate-700"
                  >
                    <option value="admin">Admin</option>
                    <option value="viewer">Viewer</option>
                  </select>
                </div>
              )}
            </For>
          </div>
        </section>
      </Show>

      {/* AI Provider & Guardrails */}
      <Show when={settings()}>
        {(s) => (
          <form onSubmit={(e) => void handleSaveSettings(e)} class="space-y-4">
            <section class="bg-white rounded-xl border border-slate-200 p-5 shadow-xs space-y-4">
              <h3 class="text-sm font-semibold text-slate-800">AI Provider & Encrypted API Keys</h3>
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

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 text-sm">
                <div>
                  <label class="text-slate-600 block text-xs font-medium mb-1">
                    Gemini API Key {s().has_gemini_key ? `(${s().masked_gemini_key})` : '(not set)'}
                  </label>
                  <input
                    type="password"
                    value={geminiApiKey()}
                    onInput={(e) => setGeminiApiKey(e.currentTarget.value)}
                    placeholder="Enter new Gemini API key..."
                    class="w-full px-3 py-2 rounded-lg border border-slate-200 font-mono text-xs focus:outline-none focus:ring-2 focus:ring-indigo-500"
                  />
                </div>
                <div>
                  <label class="text-slate-600 block text-xs font-medium mb-1">
                    OpenAI API Key {s().has_openai_key ? `(${s().masked_openai_key})` : '(not set)'}
                  </label>
                  <input
                    type="password"
                    value={openAIKey()}
                    onInput={(e) => setOpenAIKey(e.currentTarget.value)}
                    placeholder="Enter new OpenAI API key..."
                    class="w-full px-3 py-2 rounded-lg border border-slate-200 font-mono text-xs focus:outline-none focus:ring-2 focus:ring-indigo-500"
                  />
                </div>
              </div>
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

            <Show when={isAdmin()}>
              <div class="flex justify-end">
                <button
                  type="submit"
                  disabled={saving()}
                  class="px-5 py-2.5 rounded-lg bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-700 hover:to-purple-700 disabled:opacity-50 text-white text-sm font-medium transition cursor-pointer"
                >
                  {saving() ? 'Encrypting & Saving...' : 'Save AI & Guardrail Settings'}
                </button>
              </div>
            </Show>
          </form>
        )}
      </Show>
    </div>
  );
}
