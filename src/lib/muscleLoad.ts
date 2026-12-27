import type { MuscleGroup } from '@/db/schema';

import { EXERCISE_MUSCLES, type Muscle, MUSCLES, type MuscleWork } from './exerciseMuscles.generated';
import type { SetResult } from './workoutMath';

/** Custom exercises only have a muscle group, so their muscles are a sensible guess. */
const GROUP_MUSCLES: Readonly<Record<MuscleGroup, MuscleWork>> = {
  chest: { main: ['upperChest', 'lowerChest'], help: ['frontDelts', 'triceps'] },
  back: { main: ['lats', 'midBack'], help: ['rearDelts', 'biceps'] },
  shoulders: { main: ['frontDelts', 'sideDelts'], help: ['rearDelts'] },
  biceps: { main: ['biceps'], help: ['forearms'] },
  triceps: { main: ['triceps'], help: [] },
  forearms: { main: ['forearms'], help: [] },
  quads: { main: ['quads'], help: ['glutes'] },
  hamstrings: { main: ['hamstrings'], help: ['glutes'] },
  glutes: { main: ['glutes'], help: ['hamstrings'] },
  calves: { main: ['calves'], help: [] },
  abs: { main: ['abs'], help: ['obliques'] },
  full_body: { main: [], help: MUSCLES },
  cardio: { main: [], help: ['quads', 'hamstrings', 'calves'] },
};

export function musclesOfExercise(exercise: { nameKey: string | null; muscleGroup: MuscleGroup }): MuscleWork {
  const known = exercise.nameKey === null ? undefined : EXERCISE_MUSCLES[exercise.nameKey];
  return known ?? GROUP_MUSCLES[exercise.muscleGroup];
}

/** A helping muscle gets half of the set. */
const HELP_SHARE = 0.5;
const CARDIO_SECONDS_PER_SET = 10 * 60;
const MAX_CARDIO_SETS = 4;

/** Cardio has no real sets: every 10 minutes count as one, from 1 up to 4. */
function setsWorth(set: SetResult): number {
  if (!set.durationSeconds || set.reps > 0) return 1;
  return Math.min(MAX_CARDIO_SETS, Math.max(1, set.durationSeconds / CARDIO_SECONDS_PER_SET));
}

/** Completed sets per muscle. Every muscle is present, untrained ones with 0. */
export type MuscleLoad = Readonly<Record<Muscle, number>>;

export function computeMuscleLoad(
  exercises: readonly { exerciseId: string; sets: readonly SetResult[] }[],
  workOf: ReadonlyMap<string, MuscleWork>,
): MuscleLoad {
  const load = Object.fromEntries(MUSCLES.map((muscle) => [muscle, 0])) as Record<Muscle, number>;
  for (const { exerciseId, sets } of exercises) {
    const work = workOf.get(exerciseId);
    if (!work) continue;
    const count = sets.reduce((sum, set) => sum + setsWorth(set), 0);
    for (const muscle of work.main) load[muscle] += count;
    for (const muscle of work.help) load[muscle] += count * HELP_SHARE;
  }
  return load;
}

/** How red a muscle is, 0..1. Even one set is clearly visible; `target` sets give full red. */
export function loadIntensity(sets: number, target: number): number {
  if (sets <= 0) return 0;
  return 0.2 + 0.8 * Math.min(1, sets / target);
}

export function untrainedMuscles(load: MuscleLoad): Muscle[] {
  return MUSCLES.filter((muscle) => load[muscle] === 0);
}

/** Trained muscles, the most loaded first. */
export function rankedMuscles(load: MuscleLoad): { muscle: Muscle; sets: number }[] {
  return MUSCLES.filter((muscle) => load[muscle] > 0)
    .map((muscle) => ({ muscle, sets: load[muscle] }))
    .sort((a, b) => b.sets - a.sets);
}
