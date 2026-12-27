import { useLiveQuery } from 'drizzle-orm/expo-sqlite';

import { db } from '@/db/client';
import { selectPhotos } from '@/db/repositories/photos';
import type { ProgressPhoto } from '@/db/schema';

/** Progress photos, newest first; updates live. */
export function usePhotos(): ProgressPhoto[] {
  return useLiveQuery(selectPhotos(db)).data;
}

export function formatPhotoDate(takenAt: number, language: string): string {
  return new Intl.DateTimeFormat(language, { day: 'numeric', month: 'short', year: 'numeric' }).format(
    new Date(takenAt),
  );
}
