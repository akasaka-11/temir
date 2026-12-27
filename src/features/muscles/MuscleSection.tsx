import { useMemo, useState } from 'react';
import { StyleSheet, Text, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { Button } from '@/components/Button';
import { Chip } from '@/components/Chip';
import { useExerciseCatalog } from '@/features/exercises/useExerciseNames';
import type { HistoryItem } from '@/features/history/useWorkoutHistory';
import { computeMuscleLoad, rankedMuscles, untrainedMuscles } from '@/lib/muscleLoad';
import { colors, radius, spacing, typography } from '@/theme';

import { MuscleFigure } from './MuscleFigure';

const DAY_MS = 24 * 60 * 60 * 1000;
// About 10 sets per muscle a week is a common goal, so that is where the colour is full.
const PERIODS = [
  { days: 7, label: 'muscles.days7', target: 10 },
  { days: 30, label: 'muscles.days30', target: 40 },
] as const;

/** Which muscles the finished workouts have trained lately, and which were left out. */
export function MuscleSection({ history }: { history: readonly HistoryItem[] }) {
  const { t, i18n } = useTranslation();
  const { muscles } = useExerciseCatalog();
  const [period, setPeriod] = useState<(typeof PERIODS)[number]>(PERIODS[0]);
  const [showSets, setShowSets] = useState(false);

  const load = useMemo(() => {
    const since = Date.now() - period.days * DAY_MS;
    const recent = history.filter((item) => item.workout.startedAt >= since);
    return computeMuscleLoad(recent.flatMap((item) => item.stats.exercises), muscles);
  }, [history, muscles, period]);

  const trained = rankedMuscles(load);
  const untrained = untrainedMuscles(load);
  const number = new Intl.NumberFormat(i18n.language, { maximumFractionDigits: 1 });
  const most = trained[0]?.sets ?? 1;

  return (
    <View style={styles.card}>
      <View style={styles.header}>
        <Text style={styles.label}>{t('muscles.title')}</Text>
        <View style={styles.chips}>
          {PERIODS.map((p) => (
            <Chip key={p.days} label={t(p.label)} selected={p.days === period.days} onPress={() => setPeriod(p)} />
          ))}
        </View>
      </View>

      <MuscleFigure load={load} target={period.target} />

      {trained.length === 0 ? (
        <Text style={styles.muted}>{t('muscles.empty')}</Text>
      ) : (
        <>
          {untrained.length === 0 ? (
            <Text style={styles.text}>{t('muscles.allTrained')}</Text>
          ) : (
            <View style={styles.block}>
              <Text style={styles.strong}>{t('muscles.untrained')}</Text>
              <Text style={styles.text}>{untrained.map((muscle) => t(`muscles.names.${muscle}`)).join(', ')}</Text>
            </View>
          )}

          {showSets &&
            trained.map(({ muscle, sets }) => (
              <View key={muscle} style={styles.block}>
                <View style={styles.setRow}>
                  <Text style={styles.name}>{t(`muscles.names.${muscle}`)}</Text>
                  <Text style={styles.sets}>{number.format(sets)}</Text>
                </View>
                <View style={styles.track}>
                  <View style={[styles.bar, { width: `${(sets / most) * 100}%` }]} />
                </View>
              </View>
            ))}
          <Button
            compact
            variant="secondary"
            label={showSets ? t('muscles.hideSets') : t('muscles.showSets')}
            icon={showSets ? 'chevron-up' : 'chevron-down'}
            onPress={() => setShowSets(!showSets)}
          />
        </>
      )}
      <Text style={styles.muted}>{t('muscles.hint')}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  card: { backgroundColor: colors.surface, borderRadius: radius.lg, padding: spacing.lg, gap: spacing.lg },
  header: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: spacing.sm,
  },
  label: { ...typography.caption, color: colors.textMuted, textTransform: 'uppercase' },
  chips: { flexDirection: 'row', gap: spacing.xs },
  block: { gap: spacing.xs },
  strong: { ...typography.body, color: colors.text, fontWeight: '600' },
  text: { ...typography.body, color: colors.text },
  muted: { ...typography.caption, color: colors.textMuted },
  setRow: { flexDirection: 'row', justifyContent: 'space-between', gap: spacing.md },
  name: { ...typography.caption, color: colors.text, flex: 1 },
  sets: { ...typography.caption, color: colors.textMuted, fontVariant: ['tabular-nums'] },
  track: { height: 4, borderRadius: 2, backgroundColor: colors.surfaceElevated, overflow: 'hidden' },
  bar: { height: 4, borderRadius: 2, backgroundColor: colors.danger },
});
