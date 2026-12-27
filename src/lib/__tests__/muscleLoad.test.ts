import { BUILT_IN_EXERCISES } from '@/db/seed/exercises';
import { MUSCLE_GROUPS } from '@/db/schema';

import { EXERCISE_MUSCLES, MUSCLES } from '../exerciseMuscles.generated';
import { computeMuscleLoad, loadIntensity, musclesOfExercise, rankedMuscles, untrainedMuscles } from '../muscleLoad';

const set = { weightKg: 60, reps: 8 };
const work = new Map([
  ['bench', musclesOfExercise({ nameKey: 'bench_press', muscleGroup: 'chest' })],
  ['run', musclesOfExercise({ nameKey: 'outdoor_run', muscleGroup: 'cardio' })],
]);

describe('musclesOfExercise', () => {
  it('knows the muscles of every built-in exercise', () => {
    const missing = BUILT_IN_EXERCISES.filter((e) => !EXERCISE_MUSCLES[e.nameKey]?.main.length);
    expect(missing.map((e) => e.nameKey)).toEqual([]);
  });

  it('uses the muscle group for custom exercises', () => {
    expect(musclesOfExercise({ nameKey: null, muscleGroup: 'biceps' }).main).toEqual(['biceps']);
    for (const muscleGroup of MUSCLE_GROUPS) {
      const { main, help } = musclesOfExercise({ nameKey: null, muscleGroup });
      expect(main.length + help.length).toBeGreaterThan(0);
    }
  });
});

describe('computeMuscleLoad', () => {
  it('counts a set fully for main muscles and by half for helpers', () => {
    const load = computeMuscleLoad([{ exerciseId: 'bench', sets: [set, set, set] }], work);
    expect(load.lowerChest).toBe(3);
    expect(load.triceps).toBe(1.5);
    expect(load.quads).toBe(0);
  });

  it('adds up several workouts', () => {
    const load = computeMuscleLoad(
      [{ exerciseId: 'bench', sets: [set] }, { exerciseId: 'bench', sets: [set, set] }],
      work,
    );
    expect(load.lowerChest).toBe(3);
  });

  it.each([[5, 1], [30, 3], [120, 4]])('counts %p min of cardio as %p sets', (minutes, sets) => {
    const run = { weightKg: 0, reps: 0, durationSeconds: minutes * 60 };
    expect(computeMuscleLoad([{ exerciseId: 'run', sets: [run] }], work).quads).toBe(sets);
  });

  it('knows that an overhead press helps only the upper chest', () => {
    const press = new Map([['press', musclesOfExercise({ nameKey: 'overhead_press', muscleGroup: 'shoulders' })]]);
    const load = computeMuscleLoad([{ exerciseId: 'press', sets: [set] }], press);
    expect([load.frontDelts, load.upperChest, load.lowerChest]).toEqual([1, 0.5, 0]);
  });

  it('ignores unknown exercises', () => {
    expect(untrainedMuscles(computeMuscleLoad([{ exerciseId: '?', sets: [set] }], work))).toEqual([...MUSCLES]);
  });
});

describe('ranking and colour', () => {
  const load = computeMuscleLoad([{ exerciseId: 'bench', sets: [set, set] }], work);

  it('lists the most loaded muscles first and the untrained ones separately', () => {
    expect(rankedMuscles(load).map((m) => m.muscle)).toEqual(['upperChest', 'lowerChest', 'frontDelts', 'triceps']);
    expect(untrainedMuscles(load)).toHaveLength(MUSCLES.length - 4);
  });

  it('gets redder up to the target', () => {
    expect(loadIntensity(0, 10)).toBe(0);
    expect(loadIntensity(1, 10)).toBeCloseTo(0.28);
    expect(loadIntensity(25, 10)).toBe(1);
  });
});
