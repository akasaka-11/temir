import { BUILT_IN_EXERCISES } from '@/db/seed/exercises';

import { getExerciseArt } from '../exerciseArt';
import { EXERCISE_ART } from '../exerciseArt.generated';

// No correct drawing exists for these; they show an icon instead.
const WITHOUT_ART = ['reverse_pec_deck', 'swimming'];

describe('exercise drawings', () => {
  it('covers every built-in exercise except the known gaps', () => {
    const missing = BUILT_IN_EXERCISES.filter((e) => !getExerciseArt(e.id)).map((e) => e.nameKey);
    expect(missing.sort()).toEqual(WITHOUT_ART);
  });

  it('has no drawings for unknown exercises', () => {
    const keys = new Set(BUILT_IN_EXERCISES.map((e) => e.nameKey));
    expect(Object.keys(EXERCISE_ART).filter((key) => !keys.has(key))).toEqual([]);
  });

  it('returns nothing for a custom exercise', () => {
    expect(getExerciseArt('custom-id')).toBeUndefined();
  });
});
