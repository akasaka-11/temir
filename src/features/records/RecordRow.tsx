import { router } from 'expo-router';
import { Pressable, StyleSheet, Text, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { ExerciseThumb } from '@/features/exercises/ExerciseThumb';
import { formatRecordValue } from '@/features/workout/formatSet';
import type { RecordLine, RecordSummary } from '@/lib/progress';
import { useSettings } from '@/store/settings';
import { colors, spacing, typography } from '@/theme';

type Props = { record: RecordSummary; name: string };

/** Best result of one exercise; opens its progress screen. */
export function RecordRow({ record, name }: Props) {
  const { t, i18n } = useTranslation();
  const unit = useSettings((state) => state.unit);
  const lang = i18n.language;
  const { main, extra } = record;

  const value = ({ type, entry }: RecordLine) => formatRecordValue(type, entry.value, unit, lang, t);
  const reps = main.type === 'weight' && main.entry.set ? ` × ${main.entry.set.reps}` : '';
  const date = new Intl.DateTimeFormat(lang, { day: 'numeric', month: 'short', year: 'numeric' });

  return (
    <Pressable
      accessibilityRole="button"
      onPress={() => router.push({ pathname: '/exercise/[id]', params: { id: record.exerciseId } })}
      style={({ pressed }) => [styles.row, pressed && styles.pressed]}
    >
      <ExerciseThumb exerciseId={record.exerciseId} size={48} />
      <View style={styles.text}>
        <Text style={styles.name} numberOfLines={2}>
          {name}
        </Text>
        <Text style={styles.muted}>{date.format(new Date(main.entry.date))}</Text>
      </View>
      <View style={styles.values}>
        <Text style={styles.value}>
          {value(main)}
          {reps}
        </Text>
        {extra && (
          <Text style={styles.muted}>
            {extra.type === 'oneRepMax' ? `${t('history.columns.oneRepMax')} ` : ''}
            {value(extra)}
          </Text>
        )}
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: 'row', alignItems: 'center', gap: spacing.md },
  pressed: { opacity: 0.7 },
  text: { flex: 1, minWidth: 0, gap: 2 },
  name: { ...typography.body, color: colors.text, fontWeight: '500' },
  muted: { ...typography.caption, color: colors.textMuted },
  values: { alignItems: 'flex-end', gap: 2 },
  value: { ...typography.body, color: colors.text, fontWeight: '700', fontVariant: ['tabular-nums'] },
});
