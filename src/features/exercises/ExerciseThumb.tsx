import Ionicons from '@expo/vector-icons/Ionicons';
import { memo } from 'react';
import { Image, StyleSheet, View } from 'react-native';

import { colors, radius } from '@/theme';

import { getExerciseArt } from './exerciseArt';

type Props = { exerciseId: string; size?: number };

/** Small drawing of an exercise. Decorative: the name is always shown next to it. */
export const ExerciseThumb = memo(function ExerciseThumb({ exerciseId, size = 56 }: Props) {
  const art = getExerciseArt(exerciseId);
  const inner = Math.round(size * 0.88);
  return (
    <View
      style={[styles.tile, { width: size, height: size, borderRadius: size < 44 ? radius.sm : radius.md }]}
      accessible={false}
      aria-hidden
    >
      {art ? (
        <Image source={art.thumb} style={{ width: inner, height: inner }} resizeMode="contain" />
      ) : (
        <Ionicons name="barbell-outline" size={Math.round(size * 0.45)} color={colors.textMuted} />
      )}
    </View>
  );
});

const styles = StyleSheet.create({
  tile: {
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.surfaceElevated,
    overflow: 'hidden',
  },
});
