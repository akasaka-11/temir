import Storage from 'expo-sqlite/kv-store';
import { Platform } from 'react-native';
import { createJSONStorage } from 'zustand/middleware';

import { createLatestWriteQueue } from '@/lib/latestWriteQueue';

const writeSync = (name: string, value: string | null) => {
  if (value === null) Storage.removeItemSync(name);
  else Storage.setItemSync(name, value);
};

// On web a synchronous write freezes the page until the browser has saved the file. The active
// workout is saved on every keystroke, so there it is written in the background instead.
const writeInBackground = createLatestWriteQueue(
  (name, value) => (value === null ? Storage.removeItemAsync(name) : Storage.setItemAsync(name, value)),
  (error) => console.error('Failed to save app state', error),
);

const write = Platform.OS === 'web' ? writeInBackground : writeSync;

// Reads are synchronous: stores are restored before the first render (no flash of empty state).
export const persistStorage = createJSONStorage(() => ({
  getItem: (name: string) => Storage.getItemSync(name),
  setItem: (name: string, value: string) => write(name, value),
  removeItem: (name: string) => write(name, null),
}));
