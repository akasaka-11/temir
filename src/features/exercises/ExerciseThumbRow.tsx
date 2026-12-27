import { StyleSheet, Text, View } from 'react-native';

import { colors, radius, spacing, typography } from '@/theme';

import { ExerciseThumb } from './ExerciseThumb';

const SIZE = 48;
const MAX_THUMBS = 5;

/** The first exercises of a workout as drawings, then "+N" for the rest. */
export function ExerciseThumbRow({ exerciseIds }: { exerciseIds: readonly string[] }) {
  // The counter takes the place of the last drawing, so the row never gets wider.
  const shown = exerciseIds.length > MAX_THUMBS ? MAX_THUMBS - 1 : exerciseIds.length;
  const hidden = exerciseIds.length - shown;
  return (
    <View style={styles.row}>
      {exerciseIds.slice(0, shown).map((id, index) => (
        <ExerciseThumb key={`${id}-${index}`} exerciseId={id} size={SIZE} />
      ))}
      {hidden > 0 && (
        <View style={styles.more}>
          <Text style={styles.moreText}>+{hidden}</Text>
        </View>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: 'row', gap: spacing.sm },
  more: {
    width: SIZE,
    height: SIZE,
    borderRadius: radius.md,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.surfaceElevated,
  },
  moreText: { ...typography.caption, color: colors.textMuted, fontWeight: '600' },
});
