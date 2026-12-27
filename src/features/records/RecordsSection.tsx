import { router } from 'expo-router';
import { StyleSheet, Text, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { Button } from '@/components/Button';
import { useExerciseNames } from '@/features/exercises/useExerciseNames';
import type { HistoryItem } from '@/features/history/useWorkoutHistory';
import { colors, radius, spacing, typography } from '@/theme';

import { RecordRow } from './RecordRow';
import { useRecords } from './useRecords';

const SHOWN = 3;

/** The latest personal records, with a link to all of them. */
export function RecordsSection({ history }: { history: readonly HistoryItem[] }) {
  const { t } = useTranslation();
  const names = useExerciseNames();
  const records = useRecords(history);

  return (
    <View style={styles.card}>
      <Text style={styles.label}>{t('records.title')}</Text>
      {records.length === 0 && <Text style={styles.muted}>{t('records.emptyHint')}</Text>}
      {records.slice(0, SHOWN).map((record) => (
        <RecordRow key={record.exerciseId} record={record} name={names.get(record.exerciseId) ?? ''} />
      ))}
      {records.length > SHOWN && (
        <Button
          compact
          variant="secondary"
          icon="trophy-outline"
          label={t('records.all')}
          onPress={() => router.push('/records')}
        />
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  card: { backgroundColor: colors.surface, borderRadius: radius.lg, padding: spacing.lg, gap: spacing.md },
  label: { ...typography.caption, color: colors.textMuted, textTransform: 'uppercase' },
  muted: { ...typography.caption, color: colors.textMuted },
});
