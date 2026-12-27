import { StyleSheet, Text, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { ExerciseThumb } from '@/features/exercises/ExerciseThumb';
import { useExerciseNames } from '@/features/exercises/useExerciseNames';
import { type RoutineSpecItem, targetToTexts } from '@/lib/routineDraft';
import type { ImportResult } from '@/lib/routineImport';
import type { WeightUnit } from '@/lib/units';
import { colors, radius, spacing, typography } from '@/theme';

type Props = { result: ImportResult; unit: WeightUnit };

/** What will be saved from the pasted text, and which lines could not be used. */
export function ImportPreview({ result, unit }: Props) {
  const { t } = useTranslation();
  const names = useExerciseNames();

  function describeSets({ kind, sets }: RoutineSpecItem): string {
    const targets = sets.map((set) => {
      const texts = targetToTexts(set, unit);
      const [first, second] =
        kind === 'cardio'
          ? [texts.durationText, texts.distanceText && `${texts.distanceText} ${t('units.km')}`]
          : [texts.weightText && `${texts.weightText} ${t(`units.${unit}`)}`, texts.repsText];
      return [first, second].filter(Boolean).join(kind === 'cardio' ? ' · ' : ' × ');
    });
    const same = targets.every((target) => target === targets[0]);
    const details = same ? targets[0] : targets.map((target) => target || '—').join(', ');
    return [t('units.sets', { count: sets.length }), details].filter(Boolean).join(': ');
  }

  return (
    <View style={styles.container}>
      <Text style={styles.title}>{t('routineImport.previewTitle')}</Text>
      {result.issues.length > 0 && (
        <View style={styles.card}>
          {result.issues.map((issue, index) => (
            <Text key={index} style={styles.issue}>
              {t(`routineImport.issues.${issue.reason}`, { text: issue.text })}
            </Text>
          ))}
        </View>
      )}
      {result.routines.length === 0 && <Text style={styles.muted}>{t('routineImport.nothingFound')}</Text>}
      {result.routines.map((routine, index) => (
        <View key={index} style={styles.card}>
          <Text style={styles.name}>{routine.name}</Text>
          {routine.items.map((item, itemIndex) => (
            <View key={itemIndex} style={styles.item}>
              <ExerciseThumb exerciseId={item.exerciseId} size={44} />
              <View style={styles.itemText}>
                <Text style={styles.exercise}>{names.get(item.exerciseId) ?? ''}</Text>
                <Text style={styles.muted}>{describeSets(item)}</Text>
              </View>
            </View>
          ))}
        </View>
      ))}
    </View>
  );
}

const styles = StyleSheet.create({
  container: { gap: spacing.md },
  title: { ...typography.heading, color: colors.text },
  card: { gap: spacing.sm, padding: spacing.md, borderRadius: radius.lg, backgroundColor: colors.surface },
  name: { ...typography.body, color: colors.text, fontWeight: '600' },
  item: { flexDirection: 'row', alignItems: 'center', gap: spacing.md },
  itemText: { flex: 1 },
  exercise: { ...typography.body, color: colors.text },
  muted: { ...typography.caption, color: colors.textMuted },
  issue: { ...typography.caption, color: colors.danger },
});
