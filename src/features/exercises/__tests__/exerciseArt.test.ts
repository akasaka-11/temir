import { BUILT_IN_EXERCISES } from '@/db/seed/exercises';

import { getExerciseArt } from '../exerciseArt';
import { EXERCISE_ART } from '../exerciseArt.generated';

describe('exercise drawings', () => {
  it('covers every built-in exercise', () => {
    const missing = BUILT_IN_EXERCISES.filter((e) => !getExerciseArt(e.id)).map((e) => e.nameKey);
    expect(missing).toEqual([]);
  });

  it('has five frames for each exercise', () => {
    const wrong = Object.entries(EXERCISE_ART).filter(([, art]) => art.frames.length !== 5);
    expect(wrong.map(([key]) => key)).toEqual([]);
  });

  it('has no drawings for unknown exercises', () => {
    const keys = new Set(BUILT_IN_EXERCISES.map((e) => e.nameKey));
    expect(Object.keys(EXERCISE_ART).filter((key) => !keys.has(key))).toEqual([]);
  });

  it('returns nothing for a custom exercise', () => {
    expect(getExerciseArt('custom-id')).toBeUndefined();
  });
});
