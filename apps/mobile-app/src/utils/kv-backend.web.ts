// Web: the browser already has localStorage, so the SQLite-backed polyfill is
// not bundled here at all. It is undefined during static rendering, where
// there is no window.
export const backend: Storage | undefined =
  typeof globalThis.localStorage === 'undefined' ? undefined : globalThis.localStorage;
