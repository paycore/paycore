// Native: expo-sqlite installs a localStorage-compatible store backed by
// SQLite. AsyncStorage is deliberately not used — it is no longer part of
// React Native.
import 'expo-sqlite/localStorage/install';

export const backend: Storage | undefined = globalThis.localStorage;
