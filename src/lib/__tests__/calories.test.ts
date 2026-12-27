import { BUILT_IN_EXERCISES } from '@/db/seed/exercises';

import { cardioMet, estimateWorkoutCalories } from '../calories';

const MINUTE = 60_000;
const strength = { nameKey: 'squat', durationSeconds: null, distanceM: null };

describe('cardioMet', () => {
  it('uses the pace when running with a known distance', () => {
    // 10 km/h: (3.5 + 0.2 * 166.67) / 3.5
    expect(cardioMet({ nameKey: 'outdoor_run', durationSeconds: 3600, distanceM: 10_000 })).toBeCloseTo(10.52, 2);
  });

  it('treats a slow pace as walking', () => {
    expect(cardioMet({ nameKey: 'treadmill_run', durationSeconds: 3600, distanceM: 5000 })).toBeCloseTo(3.38, 2);
  });

  it('caps an impossible pace', () => {
    expect(cardioMet({ nameKey: 'outdoor_run', durationSeconds: 60, distanceM: 10_000 })).toBe(20);
  });

  it('falls back to a typical effort without distance and for custom exercises', () => {
    expect(cardioMet({ nameKey: 'outdoor_run', durationSeconds: 600, distanceM: null })).toBe(8.3);
    expect(cardioMet({ nameKey: null, durationSeconds: 600 })).toBe(6);
  });

  it('knows every built-in cardio exercise', () => {
    const unknown = cardioMet({ nameKey: 'no_such_exercise', durationSeconds: 60 });
    const missing = BUILT_IN_EXERCISES.filter((e) => e.kind === 'cardio')
      .map((e) => e.nameKey)
      .filter((nameKey) => cardioMet({ nameKey, durationSeconds: 60 }) === unknown);
    expect(missing).toEqual([]);
  });
});

describe('estimateWorkoutCalories', () => {
  it('multiplies effort, weight and time', () => {
    const sets = [{ nameKey: 'elliptical', durationSeconds: 3600, distanceM: null }];
    expect(estimateWorkoutCalories({ bodyWeightKg: 80, elapsedMs: 60 * MINUTE, sets })).toBe(400);
  });

  it('counts strength by elapsed time without the cardio part', () => {
    const sets = [...Array(15).fill(strength), { nameKey: 'elliptical', durationSeconds: 1800 }];
    // 30 min strength at 5 MET + 30 min elliptical at 5 MET
    expect(estimateWorkoutCalories({ bodyWeightKg: 80, elapsedMs: 60 * MINUTE, sets })).toBe(400);
  });

  it('limits strength time when the workout was left running', () => {
    const sets = Array(15).fill(strength);
    expect(estimateWorkoutCalories({ bodyWeightKg: 60, elapsedMs: 600 * MINUTE, sets })).toBe(300);
  });

  it('still counts a workout logged in seconds, and nothing for no sets', () => {
    const sets = Array(12).fill(strength);
    expect(estimateWorkoutCalories({ bodyWeightKg: 80, elapsedMs: 5000, sets })).toBe(80);
    expect(estimateWorkoutCalories({ bodyWeightKg: 80, elapsedMs: 60 * MINUTE, sets: [] })).toBe(0);
  });
});
