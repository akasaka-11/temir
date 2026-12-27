import { FlatList, StyleSheet, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { EmptyState } from '@/components/EmptyState';
import { useExerciseNames } from '@/features/exercises/useExerciseNames';
import { useWorkoutHistory } from '@/features/history/useWorkoutHistory';
import { RecordRow } from '@/features/records/RecordRow';
import { useRecords } from '@/features/records/useRecords';
import { colors, radius, spacing } from '@/theme';

export default function RecordsScreen() {
  const { t } = useTranslation();
  const names = useExerciseNames();
  const records = useRecords(useWorkoutHistory());

  if (records.length === 0) {
    return <EmptyState icon="trophy-outline" title={t('records.empty')} hint={t('records.emptyHint')} />;
  }
  return (
    <FlatList
      style={styles.screen}
      contentContainerStyle={styles.content}
      data={records}
      keyExtractor={(record) => record.exerciseId}
      renderItem={({ item }) => (
        <View style={styles.card}>
          <RecordRow record={item} name={names.get(item.exerciseId) ?? ''} />
        </View>
      )}
    />
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: colors.background },
  content: { padding: spacing.lg, gap: spacing.sm, paddingBottom: spacing.xxl },
  card: { backgroundColor: colors.surface, borderRadius: radius.lg, padding: spacing.md },
});
