import { and, asc, desc, eq, inArray, isNotNull, isNull } from 'drizzle-orm';

import type { CompletedSet } from '@/lib/activeWorkout';
import { type HistorySetRow, pickLatestBlocks } from '@/lib/history';
import { newId } from '@/lib/id';
import type { ExerciseHistoryRow } from '@/lib/progress';
import { bestsOf, type ExerciseBests, type SetResult } from '@/lib/workoutMath';

import type { Database } from '../client';
import { type Workout, workouts, workoutSets } from '../schema';
import { runTransaction } from '../transaction';

const finishedAndAlive = and(isNotNull(workouts.finishedAt), isNull(workouts.deletedAt));

/** Completed sets of every finished workout for the given exercises, newest workout first. */
function selectHistory(db: Database, exerciseIds: readonly string[]) {
  return db
    .select({
      workoutId: workoutSets.workoutId,
      exerciseId: workoutSets.exerciseId,
      exercisePosition: workoutSets.exercisePosition,
      weightKg: workoutSets.weightKg,
      reps: workoutSets.reps,
      durationSeconds: workoutSets.durationSeconds,
      distanceM: workoutSets.distanceM,
    })
    .from(workoutSets)
    .innerJoin(workouts, eq(workouts.id, workoutSets.workoutId))
    .where(
      and(
        inArray(workoutSets.exerciseId, [...exerciseIds]),
        eq(workoutSets.isCompleted, true),
        isNull(workoutSets.deletedAt),
        finishedAndAlive,
      ),
    )
    .orderBy(desc(workouts.startedAt), asc(workoutSets.exercisePosition), asc(workoutSets.setIndex))
    .all();
}

/**
 * Sets from the most recent finished workout that contains each exercise.
 * If the exercise was done in several blocks there, the first block is used.
 */
export function getPreviousSets(
  db: Database,
  exerciseIds: readonly string[],
): Map<string, SetResult[]> {
  if (exerciseIds.length === 0) return new Map();
  return pickLatestBlocks(selectHistory(db, exerciseIds));
}

/** All-time bests per exercise, used to detect new personal records. */
export function getExerciseBests(
  db: Database,
  exerciseIds: readonly string[],
): Map<string, ExerciseBests> {
  const grouped = new Map<string, SetResult[]>();
  if (exerciseIds.length === 0) return new Map();
  for (const row of selectHistory(db, exerciseIds)) {
    const sets = grouped.get(row.exerciseId) ?? [];
    sets.push({ weightKg: row.weightKg, reps: row.reps });
    grouped.set(row.exerciseId, sets);
  }
  return new Map([...grouped].map(([id, sets]) => [id, bestsOf(sets)]));
}

/** Every completed set of one exercise from finished workouts, with the workout date. */
export function getExerciseHistory(db: Database, exerciseId: string): ExerciseHistoryRow[] {
  return db
    .select({
      workoutId: workoutSets.workoutId,
      startedAt: workouts.startedAt,
      weightKg: workoutSets.weightKg,
      reps: workoutSets.reps,
      durationSeconds: workoutSets.durationSeconds,
      distanceM: workoutSets.distanceM,
    })
    .from(workoutSets)
    .innerJoin(workouts, eq(workouts.id, workoutSets.workoutId))
    .where(
      and(
        eq(workoutSets.exerciseId, exerciseId),
        eq(workoutSets.isCompleted, true),
        isNull(workoutSets.deletedAt),
        finishedAndAlive,
      ),
    )
    .orderBy(asc(workouts.startedAt), asc(workoutSets.setIndex))
    .all();
}

/** Finished, not deleted workouts, newest first. Pass to useLiveQuery. */
export function selectFinishedWorkouts(db: Database) {
  return db.select().from(workouts).where(finishedAndAlive).orderBy(desc(workouts.startedAt));
}

/** All saved sets of the given workouts, for building list/detail stats. */
export function getSetsForWorkouts(db: Database, workoutIds: readonly string[]): HistorySetRow[] {
  if (workoutIds.length === 0) return [];
  return db
    .select({
      workoutId: workoutSets.workoutId,
      exerciseId: workoutSets.exerciseId,
      exercisePosition: workoutSets.exercisePosition,
      setIndex: workoutSets.setIndex,
      weightKg: workoutSets.weightKg,
      reps: workoutSets.reps,
      durationSeconds: workoutSets.durationSeconds,
      distanceM: workoutSets.distanceM,
    })
    .from(workoutSets)
    .where(
      and(
        inArray(workoutSets.workoutId, [...workoutIds]),
        eq(workoutSets.isCompleted, true),
        isNull(workoutSets.deletedAt),
      ),
    )
    .all();
}

export function getWorkout(db: Database, id: string): Workout | undefined {
  return db
    .select()
    .from(workouts)
    .where(and(eq(workouts.id, id), isNull(workouts.deletedAt)))
    .get();
}

/** Soft delete: keeps the row with deleted_at so a future sync can propagate the deletion. */
export function deleteWorkout(db: Database, id: string): void {
  const now = Date.now();
  db.update(workouts).set({ deletedAt: now, updatedAt: now }).where(eq(workouts.id, id)).run();
}

/** Soft-deletes every saved workout (the workout in progress is not in the DB, so it stays). */
export function deleteAllWorkouts(db: Database): void {
  const now = Date.now();
  db.update(workouts).set({ deletedAt: now, updatedAt: now }).where(isNull(workouts.deletedAt)).run();
}

export type FinishedWorkoutInput = {
  id: string;
  name: string;
  startedAt: number;
  finishedAt: number;
  routineId: string | null;
  bodyWeightKg: number | null;
  sets: readonly CompletedSet[];
};

export function saveFinishedWorkout(db: Database, input: FinishedWorkoutInput): void {
  const now = Date.now();
  runTransaction(db, (tx) => {
    tx.insert(workouts)
      .values({
        id: input.id,
        name: input.name,
        startedAt: input.startedAt,
        finishedAt: input.finishedAt,
        routineId: input.routineId,
        notes: null,
        bodyWeightKg: input.bodyWeightKg,
        createdAt: now,
        updatedAt: now,
      })
      .run();
    if (input.sets.length > 0) {
      tx.insert(workoutSets)
        .values(
          input.sets.map((set) => ({
            id: newId(),
            workoutId: input.id,
            exerciseId: set.exerciseId,
            exercisePosition: set.exercisePosition,
            setIndex: set.setIndex,
            weightKg: set.weightKg,
            reps: set.reps,
            durationSeconds: set.durationSeconds,
            distanceM: set.distanceM,
            rpe: null,
            isCompleted: true,
            createdAt: now,
            updatedAt: now,
          })),
        )
        .run();
    }
  });
}
