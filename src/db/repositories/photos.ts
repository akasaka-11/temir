import { and, desc, eq, isNull } from 'drizzle-orm';

import type { Database } from '../client';
import { type ProgressPhoto, progressPhotos } from '../schema';

/** Photos, newest first. Pass to useLiveQuery. */
export function selectPhotos(db: Database) {
  return db
    .select()
    .from(progressPhotos)
    .where(isNull(progressPhotos.deletedAt))
    .orderBy(desc(progressPhotos.takenAt), desc(progressPhotos.createdAt));
}

export function getPhoto(db: Database, id: string): ProgressPhoto | undefined {
  return db
    .select()
    .from(progressPhotos)
    .where(and(eq(progressPhotos.id, id), isNull(progressPhotos.deletedAt)))
    .get();
}

export function insertPhoto(
  db: Database,
  photo: { id: string; takenAt: number; bodyWeightKg: number | null },
): void {
  const now = Date.now();
  db.insert(progressPhotos)
    .values({ ...photo, createdAt: now, updatedAt: now })
    .run();
}

export function updatePhotoDate(db: Database, id: string, takenAt: number): void {
  db.update(progressPhotos).set({ takenAt, updatedAt: Date.now() }).where(eq(progressPhotos.id, id)).run();
}

/** Soft delete of the row; the picture itself is deleted for real by the caller. */
export function deletePhotoRow(db: Database, id: string): void {
  const now = Date.now();
  db.update(progressPhotos).set({ deletedAt: now, updatedAt: now }).where(eq(progressPhotos.id, id)).run();
}
