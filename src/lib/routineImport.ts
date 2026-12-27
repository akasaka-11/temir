import type { ExerciseKind } from '@/db/schema';

import {
  DEFAULT_STRENGTH_SETS,
  EMPTY_TARGET,
  MAX_ROUTINE_NAME_LENGTH,
  MAX_TARGET_SETS,
  parseTargetSet,
  type RoutineSpecItem,
} from './routineDraft';
import { matchesQuery, normalizeForSearch } from './search';
import type { WeightUnit } from './units';

// Templates as plain text, so an AI chat can write them and the user can paste the answer:
//
//   # Template name
//   Exercise | sets | weight | reps            strength
//   Exercise | sets | minutes | kilometres     cardio
//
// "20/25/30" gives each set its own value, "-" means no target. The parser is forgiving about
// what chats usually add around it (code fences, bullets, bold text, Markdown tables).

export type ImportExercise = {
  id: string;
  kind: ExerciseKind;
  /** Every name the exercise may be written with (all app languages). */
  names: readonly string[];
};

export type ImportedRoutine = { name: string; items: RoutineSpecItem[] };

/** unknownExercise and notUnderstood lines are skipped; badValues keeps the exercise with empty targets. */
export type ImportIssue = { text: string; reason: 'unknownExercise' | 'badValues' | 'notUnderstood' };

export type ImportResult = { routines: ImportedRoutine[]; issues: ImportIssue[] };

type Options = { exercises: readonly ImportExercise[]; unit: WeightUnit; defaultName: string };

const UNIT_WORDS = {
  kg: /\s*(кг|kgs?)\.?$/i,
  lb: /\s*(lbs?|фунт[а-я]*)\.?$/i,
  reps: /\s*(повт[а-я]*|раза?|reps?|қайталау)\.?$/i,
  minutes: /\s*(мин[а-я]*|min[a-z]*)\.?$/i,
  km: /\s*(км|km)\.?$/i,
};

/** "20/25/30 kg" -> ["20", "25", "30"]; a value without digits ("-", "bodyweight") is empty. */
function splitValues(cell: string, unitWord: RegExp): string[] {
  return cell.split('/').map((part) => (/\d/.test(part) ? part.trim().replace(unitWord, '') : ''));
}

const isRow = (line: string) => /[|;\t]/.test(line);

function findExercise(name: string, exercises: readonly ImportExercise[]): ImportExercise | undefined {
  const wanted = normalizeForSearch(name);
  if (!wanted) return undefined;
  const exact = exercises.find((e) => e.names.some((n) => normalizeForSearch(n) === wanted));
  if (exact) return exact;
  // Shortened names are fine only when they can mean a single exercise.
  const similar = exercises.filter((e) => e.names.some((n) => matchesQuery(n, name)));
  return similar.length === 1 ? similar[0] : undefined;
}

function parseSets(cells: readonly string[], kind: ExerciseKind, unit: WeightUnit) {
  const cardio = kind === 'cardio';
  const [countCell = '', firstCell = '', secondCell = ''] = cells;
  // A time range ("15-20" min) becomes its lower bound: time targets have no ranges.
  const first = cardio
    ? splitValues(firstCell, UNIT_WORDS.minutes).map((value) => value.replace(/^([\d:]+)\s*[-–—]\s*[\d:]+$/, '$1'))
    : splitValues(firstCell, UNIT_WORDS[unit]);
  const second = splitValues(secondCell, cardio ? UNIT_WORDS.km : UNIT_WORDS.reps);

  const countMatch = /^(\d+)(\s*[^\d\s]+)?$/.exec(countCell);
  const fallbackCount = cardio ? 1 : DEFAULT_STRENGTH_SETS;
  const listed = Math.max(first.length, second.length);
  const wantedCount = Math.max(countMatch ? Number(countMatch[1]) : listed > 1 ? listed : fallbackCount, listed, 1);
  const count = Math.min(wantedCount, MAX_TARGET_SETS);
  let valid = wantedCount === count && (countMatch !== null || !/\d/.test(countCell));

  const sets = Array.from({ length: count }, (_, index) => {
    // A short list repeats its last value for the remaining sets.
    const a = first[Math.min(index, first.length - 1)]!;
    const b = second[Math.min(index, second.length - 1)]!;
    const texts = cardio ? { durationText: a, distanceText: b } : { weightText: a, repsText: b };
    const target = parseTargetSet(texts, kind, unit);
    if (!target) valid = false;
    return target ?? EMPTY_TARGET;
  });
  return { sets, valid };
}

export function parseRoutineText(text: string, { exercises, unit, defaultName }: Options): ImportResult {
  const routines: ImportedRoutine[] = [];
  const issues: ImportIssue[] = [];
  let current: ImportedRoutine | null = null;
  const lines = text.split(/\r?\n/);

  function startRoutine(name: string) {
    current = { name: name.trim().slice(0, MAX_ROUTINE_NAME_LENGTH).trim(), items: [] };
    routines.push(current);
    return current;
  }

  for (const [index, rawLine] of lines.entries()) {
    const line = rawLine.replace(/\*\*|`/g, '').trim();
    if (!line) continue;

    const header = /^#+\s*(.+)$/.exec(line);
    if (header) {
      startRoutine(header[1]!);
      continue;
    }

    if (!isRow(line)) {
      // Copying from a chat can lose the "#": a line right above the exercises is still a title,
      // at the start or after a blank line (otherwise it is a remark between two exercises).
      const startsBlock: boolean = current === null || !lines[index - 1]?.trim();
      if (startsBlock && isRow(lines[index + 1] ?? '')) {
        startRoutine(line.replace(/:$/, ''));
        continue;
      }
      // Skip a code fence's language ("```text"); report anything else so nothing disappears silently.
      if (!rawLine.trim().startsWith('```')) issues.push({ text: line, reason: 'notUnderstood' });
      continue;
    }
    if (/^[\s|:;-]+$/.test(line)) continue; // Markdown table separator

    const cells = line
      .replace(/^\||\|$/g, '')
      .split(/[|;\t]/)
      .map((cell) => cell.trim());
    const name = cells[0]!.replace(/^(?:[-•*]|\d+[.)])\s+/, '');
    const exercise = findExercise(name, exercises);
    if (!exercise) {
      // A table's title row has no numbers at all.
      if (cells.slice(1).some((cell) => /\d/.test(cell))) issues.push({ text: name, reason: 'unknownExercise' });
      else issues.push({ text: line, reason: 'notUnderstood' });
      continue;
    }

    const { sets, valid } = parseSets(cells.slice(1), exercise.kind, unit);
    if (!valid) issues.push({ text: line, reason: 'badValues' });
    const routine: ImportedRoutine = current ?? startRoutine(defaultName);
    routine.items.push({ exerciseId: exercise.id, kind: exercise.kind, sets });
  }

  return { routines: routines.filter((routine) => routine.items.length > 0), issues };
}
