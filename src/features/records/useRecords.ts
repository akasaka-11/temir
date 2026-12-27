import { useMemo } from 'react';

import type { HistoryItem } from '@/features/history/useWorkoutHistory';
import { type RecordSummary, summarizeRecords } from '@/lib/progress';

/** Best results of every exercise, the most recent record first. */
export function useRecords(history: readonly HistoryItem[]): RecordSummary[] {
  return useMemo(
    () =>
      summarizeRecords(
        history.map(({ workout, stats }) => ({
          id: workout.id,
          startedAt: workout.startedAt,
          exercises: stats.exercises,
        })),
      ),
    [history],
  );
}
