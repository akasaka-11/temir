// Rough energy estimate: kcal = MET x body weight (kg) x hours.
// MET values follow the Compendium of Physical Activities; walking and running with a known
// distance use the ACSM equations. Expect a real-life error of 20-30 % in either direction.

/** Typical moderate effort for built-in cardio exercises (by name_key). */
const CARDIO_MET: Record<string, number> = {
  treadmill_run: 8.3,
  outdoor_run: 8.3,
  incline_walk: 6.5,
  stationary_bike: 6.8,
  rowing_machine: 7,
  elliptical: 5,
  stair_climber: 9,
  jump_rope: 10,
  swimming: 5.8,
};
const DEFAULT_CARDIO_MET = 6;
/** Between light (3.5) and vigorous (6) resistance training, pauses included. */
const STRENGTH_MET = 5;

const DISTANCE_BASED = new Set(['treadmill_run', 'outdoor_run']);
/** Above this speed people run instead of walking. */
const RUNNING_FROM_KMH = 7;
const MAX_MET = 20;

// A forgotten "Finish" button must not count as hours of training, and a workout that is
// logged afterwards in a minute must not count as nothing.
const MIN_MINUTES_PER_STRENGTH_SET = 1;
const MAX_MINUTES_PER_STRENGTH_SET = 4;

export type CalorieSet = {
  /** Built-in exercise key; null for custom exercises. */
  nameKey: string | null;
  /** Filled for cardio sets only. */
  durationSeconds?: number | null;
  distanceM?: number | null;
};

/** Effort of a cardio set; the pace is used where it says something about the effort. */
export function cardioMet(set: CalorieSet): number {
  const { nameKey, durationSeconds, distanceM } = set;
  if (nameKey !== null && DISTANCE_BASED.has(nameKey) && durationSeconds && distanceM) {
    const metersPerMinute = distanceM / (durationSeconds / 60);
    const isRunning = (metersPerMinute * 60) / 1000 >= RUNNING_FROM_KMH;
    const oxygen = 3.5 + (isRunning ? 0.2 : 0.1) * metersPerMinute;
    return Math.min(MAX_MET, oxygen / 3.5);
  }
  return (nameKey !== null ? CARDIO_MET[nameKey] : undefined) ?? DEFAULT_CARDIO_MET;
}

/** Estimated kcal of a whole workout, rounded to 5 because the estimate is not more precise. */
export function estimateWorkoutCalories(input: {
  bodyWeightKg: number;
  elapsedMs: number;
  sets: readonly CalorieSet[];
}): number {
  let cardioMinutes = 0;
  let metMinutes = 0;
  let strengthSets = 0;
  for (const set of input.sets) {
    if (set.durationSeconds) {
      const minutes = set.durationSeconds / 60;
      cardioMinutes += minutes;
      metMinutes += minutes * cardioMet(set);
    } else {
      strengthSets += 1;
    }
  }
  const strengthMinutes = Math.min(
    strengthSets * MAX_MINUTES_PER_STRENGTH_SET,
    Math.max(strengthSets * MIN_MINUTES_PER_STRENGTH_SET, input.elapsedMs / 60_000 - cardioMinutes),
  );
  metMinutes += strengthMinutes * STRENGTH_MET;
  return Math.round((metMinutes * input.bodyWeightKg) / 60 / 5) * 5;
}
