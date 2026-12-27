import type { Workout } from '@/db/schema';
import { estimateWorkoutCalories } from '@/lib/calories';
import type { WorkoutStats } from '@/lib/history';

/**
 * Estimated kcal of a saved workout, or null while the body weight is unknown.
 * The weight on the day of the workout wins, so old estimates do not move with the scale.
 */
export function caloriesOfWorkout(
  workout: Pick<Workout, 'startedAt' | 'finishedAt' | 'bodyWeightKg'>,
  stats: WorkoutStats | undefined,
  nameKeys: ReadonlyMap<string, string>,
  currentWeightKg: number | null,
): number | null {
  const bodyWeightKg = workout.bodyWeightKg ?? currentWeightKg;
  if (bodyWeightKg === null || !stats) return null;
  return estimateWorkoutCalories({
    bodyWeightKg,
    elapsedMs: (workout.finishedAt ?? workout.startedAt) - workout.startedAt,
    sets: stats.exercises.flatMap((exercise) =>
      exercise.sets.map((set) => ({ ...set, nameKey: nameKeys.get(exercise.exerciseId) ?? null })),
    ),
  });
}

/** "≈ 320" in the user's language; the unit is added by the caller. */
export function formatCalories(kcal: number, language: string): string {
  return `≈ ${new Intl.NumberFormat(language).format(kcal)}`;
}
