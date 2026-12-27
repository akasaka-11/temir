import type { TFunction } from 'i18next';

import type { Exercise } from '@/db/schema';
import { resources } from '@/i18n';
import { getExerciseName } from '@/lib/exercises';
import type { ImportExercise } from '@/lib/routineImport';
import type { WeightUnit } from '@/lib/units';

/** Exercises with their names in every app language, so the pasted text may use any of them. */
export function toImportExercises(exercises: readonly Exercise[]): ImportExercise[] {
  return exercises.map((exercise) => ({
    id: exercise.id,
    kind: exercise.kind,
    names: Object.values(resources).map((r) => getExerciseName(exercise, r.translation.exerciseNames)),
  }));
}

/** A short sample of the text format (see src/lib/routineImport.ts) in the current language. */
export function buildImportExample(t: TFunction): string {
  return [
    '# Full Body A',
    `${t('exerciseNames.squat')} | 3 | 60 | 8`,
    `${t('exerciseNames.incline_dumbbell_press')} | 3 | 20/25/30 | 8-12`,
    `${t('exerciseNames.pull_up')} | 3 | - | 6-10`,
    `${t('exerciseNames.treadmill_run')} | 1 | 15 | 2.5`,
  ].join('\n');
}

/** Instructions for an AI chat: the format, a sample and the exercises the app knows. */
export function buildAiPrompt(exercises: readonly Exercise[], unit: WeightUnit, t: TFunction): string {
  const translated = t('exerciseNames', { returnObjects: true }) as Record<string, string>;
  const list = (kind: Exercise['kind']) =>
    exercises
      .filter((exercise) => exercise.kind === kind)
      .map((exercise) => getExerciseName(exercise, translated))
      .join('\n');
  return t('routineImport.prompt', {
    unit: t(`units.${unit}`),
    example: buildImportExample(t),
    strength: list('strength'),
    cardio: list('cardio'),
  });
}
