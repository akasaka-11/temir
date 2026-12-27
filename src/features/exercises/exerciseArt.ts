import { BUILT_IN_EXERCISES } from '@/db/seed/exercises';

import { EXERCISE_ART, type ExerciseArt } from './exerciseArt.generated';

const artById = new Map<string, ExerciseArt | undefined>(
  BUILT_IN_EXERCISES.map((exercise) => [exercise.id, EXERCISE_ART[exercise.nameKey]]),
);

/** Drawing of a built-in exercise; undefined for custom ones and those without a correct drawing. */
export function getExerciseArt(exerciseId: string): ExerciseArt | undefined {
  return artById.get(exerciseId);
}
