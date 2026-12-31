import axios from 'axios';
import { createSignal, Show } from 'solid-js';
import { loginDemoUser, loginUser, registerUser } from '../services/api';
import type { User } from '../types/analytics';

interface LoginPageProps {
  onAuthenticated: (user: User) => void;
}

export default function LoginPage(props: LoginPageProps) {
  const [mode, setMode] = createSignal<'login' | 'register'>('login');
  const [name, setName] = createSignal('');
  const [email, setEmail] = createSignal('');
  const [password, setPassword] = createSignal('');
  const [loading, setLoading] = createSignal(false);
  const [error, setError] = createSignal<string | null>(null);

  const extractErr = (err: unknown) => {
    if (axios.isAxiosError(err)) {
      const data = err.response?.data as { error?: string } | undefined;
      if (data?.error) return data.error;
    }
    return err instanceof Error ? err.message : 'Authentication failed';
  };

  const handleSubmit = async (e: Event) => {
    e.preventDefault();
    setLoading(true);
    setError(null);
    try {
      const res =
        mode() === 'login'
          ? await loginUser(email(), password())
          : await registerUser(name(), email(), password());
      props.onAuthenticated(res.user);
    } catch (err) {
      setError(extractErr(err));
    } finally {
      setLoading(false);
    }
  };

  const handleDemo = async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await loginDemoUser();
      props.onAuthenticated(res.user);
    } catch (err) {
      setError(extractErr(err));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div class="min-h-screen bg-slate-50 flex items-center justify-center p-6">
      <div class="w-full max-w-md bg-white rounded-2xl border border-slate-200 shadow-sm p-8 space-y-6">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-indigo-600 to-purple-600 flex items-center justify-center text-white font-bold shadow-sm">
            IQ
          </div>
          <div>
            <h1 class="text-xl font-bold text-slate-900">InsightQL</h1>
            <p class="text-xs text-slate-500">Natural Language to SQL Analytics</p>
          </div>
        </div>

        <div class="flex rounded-lg bg-slate-100 p-1 text-xs font-medium">
          <button
            type="button"
            onClick={() => {
              setMode('login');
              setError(null);
            }}
            class={`flex-1 py-2 rounded-md transition cursor-pointer ${
              mode() === 'login' ? 'bg-white text-indigo-700 shadow-xs' : 'text-slate-600'
            }`}
          >
            Sign In
          </button>
          <button
            type="button"
            onClick={() => {
              setMode('register');
              setError(null);
            }}
            class={`flex-1 py-2 rounded-md transition cursor-pointer ${
              mode() === 'register' ? 'bg-white text-indigo-700 shadow-xs' : 'text-slate-600'
            }`}
          >
            Create Account
          </button>
        </div>

        <Show when={error()}>
          {(err) => (
            <div class="p-3 rounded-lg bg-rose-50 border border-rose-200 text-rose-700 text-xs">
              {err()}
            </div>
          )}
        </Show>

        <form onSubmit={(e) => void handleSubmit(e)} class="space-y-4">
          <Show when={mode() === 'register'}>
            <div>
              <label class="block text-xs font-medium text-slate-700 mb-1">Full Name</label>
              <input
                type="text"
                required
                value={name()}
                onInput={(e) => setName(e.currentTarget.value)}
                placeholder="Rohit Kumbhar"
                class="w-full px-3.5 py-2.5 rounded-lg border border-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
              />
            </div>
          </Show>

          <div>
            <label class="block text-xs font-medium text-slate-700 mb-1">Email</label>
            <input
              type="email"
              required
              value={email()}
              onInput={(e) => setEmail(e.currentTarget.value)}
              placeholder="analyst@company.com"
              class="w-full px-3.5 py-2.5 rounded-lg border border-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
            />
          </div>

          <div>
            <label class="block text-xs font-medium text-slate-700 mb-1">Password</label>
            <input
              type="password"
              required
              minLength={6}
              value={password()}
              onInput={(e) => setPassword(e.currentTarget.value)}
              placeholder="Minimum 6 characters"
              class="w-full px-3.5 py-2.5 rounded-lg border border-slate-200 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
            />
          </div>

          <button
            type="submit"
            disabled={loading()}
            class="w-full py-2.5 rounded-lg bg-gradient-to-r from-indigo-600 to-purple-600 hover:from-indigo-700 hover:to-purple-700 disabled:opacity-50 text-white text-sm font-medium transition cursor-pointer"
          >
            {loading() ? 'Please wait...' : mode() === 'login' ? 'Sign In' : 'Create Account'}
          </button>
        </form>

        <div class="relative flex items-center py-1">
          <div class="flex-grow border-t border-slate-200" />
          <span class="mx-3 text-[11px] uppercase text-slate-400 font-medium">or</span>
          <div class="flex-grow border-t border-slate-200" />
        </div>

        <button
          type="button"
          disabled={loading()}
          onClick={() => void handleDemo()}
          class="w-full py-2.5 rounded-lg border border-indigo-200 bg-indigo-50 hover:bg-indigo-100 text-indigo-700 text-sm font-medium transition cursor-pointer"
        >
          Sign in as Demo Analyst (1-Click)
        </button>
      </div>
    </div>
  );
}
