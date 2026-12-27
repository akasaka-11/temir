import { EMPTY_TARGET } from '../routineDraft';
import { type ImportExercise, parseRoutineText } from '../routineImport';

const exercises: ImportExercise[] = [
  { id: 'incline', kind: 'strength', names: ['Incline Bench Press (Dumbbell)', 'Жим гантелей на наклонной скамье'] },
  { id: 'bench', kind: 'strength', names: ['Bench Press (Barbell)', 'Жим штанги лёжа'] },
  { id: 'pullup', kind: 'strength', names: ['Pull Up', 'Подтягивания'] },
  { id: 'run', kind: 'cardio', names: ['Running (Treadmill)', 'Бег на дорожке'] },
];
const parse = (text: string, unit: 'kg' | 'lb' = 'kg') =>
  parseRoutineText(text, { exercises, unit, defaultName: 'Workout' });
const strength = (weightKg: number | null, reps: number | null, repsMax: number | null = null) => ({
  ...EMPTY_TARGET,
  weightKg,
  reps,
  repsMax,
});

describe('parseRoutineText', () => {
  it('reads several templates with per-set weights, ranges and cardio', () => {
    const { routines, issues } = parse(`# Full Body A
Жим гантелей на наклонной скамье | 3 | 20/25/30 | 8-12
Подтягивания | 2 | - | 10/8

# Cardio
Бег на дорожке | 1 | 25 | 3,5`);
    expect(issues).toEqual([]);
    expect(routines).toEqual([
      {
        name: 'Full Body A',
        items: [
          { exerciseId: 'incline', kind: 'strength', sets: [strength(20, 8, 12), strength(25, 8, 12), strength(30, 8, 12)] },
          { exerciseId: 'pullup', kind: 'strength', sets: [strength(null, 10), strength(null, 8)] },
        ],
      },
      {
        name: 'Cardio',
        items: [{ exerciseId: 'run', kind: 'cardio', sets: [{ ...EMPTY_TARGET, durationSeconds: 1500, distanceM: 3500 }] }],
      },
    ]);
  });

  it('accepts what chats add: fences, tables, bullets, bold, units and other languages', () => {
    const { routines, issues } = parse(`\`\`\`text
## **Push**
|---|---|---|---|
| Bench press (barbell) | 2 | 60 кг | 8 повторений |
1. **Жим штанги лежа** ; 2 подхода ; 60kg ; 8
- Running (Treadmill) | 1 | 25 мин | 3 km
\`\`\``);
    expect(issues).toEqual([]);
    expect(routines).toHaveLength(1);
    expect(routines[0]!.name).toBe('Push');
    expect(routines[0]!.items.map((i) => i.exerciseId)).toEqual(['bench', 'bench', 'run']);
    expect(routines[0]!.items[1]!.sets).toEqual([strength(60, 8), strength(60, 8)]);
    expect(routines[0]!.items[2]!.sets[0]).toMatchObject({ durationSeconds: 1500, distanceM: 3000 });
  });

  it('keeps titles that lost their "#" and reads a time range as its lower bound', () => {
    const { routines, issues } = parse(`Full Body
Жим гантелей на наклонной скамье | 4 | 20/25/30/30 | 8-12
отдых две минуты
Подтягивания | 3 | - | 6-10

День 2:
Бег на дорожке | 1 | 15-20 | -`);
    expect(routines.map((r) => r.name)).toEqual(['Full Body', 'День 2']);
    expect(routines[0]!.items.map((i) => i.sets.length)).toEqual([4, 3]);
    expect(routines[1]!.items[0]!.sets[0]).toMatchObject({ durationSeconds: 900, distanceM: null });
    expect(issues).toEqual([{ text: 'отдых две минуты', reason: 'notUnderstood' }]);
  });

  it('uses the default name and default set counts', () => {
    const { routines } = parse('Bench Press (Barbell) |\nБег на дорожке | - | 20');
    expect(routines[0]!.name).toBe('Workout');
    expect(routines[0]!.items.map((i) => i.sets.length)).toEqual([3, 1]);
  });

  it('accepts a shortened name only when it is unambiguous', () => {
    expect(parse('Pull | 3 | - | 8').routines[0]!.items[0]!.exerciseId).toBe('pullup');
    expect(parse('Bench press | 3 | 60 | 8').issues).toEqual([{ text: 'Bench press', reason: 'unknownExercise' }]);
  });

  it('reports what it could not use instead of dropping it silently', () => {
    const { routines, issues } = parse(`Вот твой план!
# Day 1
Полёт на Луну | 3 | 10 | 8
Подтягивания | 3 | - | сто 8
# Empty day`);
    expect(issues).toEqual([
      { text: 'Вот твой план!', reason: 'notUnderstood' },
      { text: 'Полёт на Луну', reason: 'unknownExercise' },
      { text: 'Подтягивания | 3 | - | сто 8', reason: 'badValues' },
    ]);
    expect(routines).toHaveLength(1);
    expect(routines[0]!.items[0]!.sets).toEqual([EMPTY_TARGET, EMPTY_TARGET, EMPTY_TARGET]);
  });

  it('reads weights in the chosen unit and rejects the other one', () => {
    expect(parse('Bench Press (Barbell) | 1 | 100 lb | 5', 'lb').routines[0]!.items[0]!.sets[0]!.weightKg).toBeCloseTo(45.36, 1);
    expect(parse('Bench Press (Barbell) | 1 | 100 lb | 5', 'kg').issues[0]!.reason).toBe('badValues');
  });

  it('limits the number of sets and handles empty text', () => {
    const { routines, issues } = parse('Pull Up | 500 | - | 8');
    expect(routines[0]!.items[0]!.sets).toHaveLength(20);
    expect(issues[0]!.reason).toBe('badValues');
    expect(parse('  \n ')).toEqual({ routines: [], issues: [] });
  });
});
