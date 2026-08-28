import { useCallback, useSyncExternalStore } from 'react';

import { storage } from '@/utils/storage';

/** Reads and writes a persisted value, re-rendering every subscriber on write. */
export function useStorage<T>(key: string, fallback: T): [T, (value: T) => void] {
  const value = useSyncExternalStore(
    useCallback((notify) => storage.subscribe(key, notify), [key]),
    useCallback(() => storage.get(key, fallback), [key, fallback]),
    useCallback(() => fallback, [fallback])
  );

  const setValue = useCallback((next: T) => storage.set(key, next), [key]);

  return [value, setValue];
}
