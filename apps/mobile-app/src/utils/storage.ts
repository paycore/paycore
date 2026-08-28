import { backend } from '@/utils/kv-backend';

/**
 * Small synchronous key-value store.
 *
 * Reads are synchronous, which is what lets a route decide on its first render
 * whether onboarding has been seen — no loading state, no flash of the wrong
 * screen. The backing store is per-platform: the browser's localStorage on
 * web, a SQLite-backed equivalent on native.
 */
type Listener = () => void;

const listeners = new Map<string, Set<Listener>>();

export const storage = {
  get<T>(key: string, fallback: T): T {
    try {
      const value = backend?.getItem(key);
      return value == null ? fallback : (JSON.parse(value) as T);
    } catch {
      // Unreadable or corrupt values must never take the app down; the
      // caller's default is always a safe answer.
      return fallback;
    }
  },

  set<T>(key: string, value: T): void {
    try {
      backend?.setItem(key, JSON.stringify(value));
    } catch {
      // Storage being unavailable is not worth crashing over.
    }
    listeners.get(key)?.forEach((notify) => notify());
  },

  subscribe(key: string, listener: Listener): () => void {
    const existing = listeners.get(key) ?? new Set<Listener>();
    existing.add(listener);
    listeners.set(key, existing);

    return () => {
      existing.delete(listener);
    };
  },
};
