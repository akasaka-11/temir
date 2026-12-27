import { Pressable, StyleSheet, Text } from 'react-native';
import { useTranslation } from 'react-i18next';

import type { ProgressPhoto } from '@/db/schema';
import { colors, radius, spacing, typography } from '@/theme';

import { thumbName } from './addPhoto';
import { PhotoImage } from './PhotoImage';
import { formatPhotoDate } from './usePhotos';

type Props = { photo: ProgressPhoto; width: number; selected?: boolean; onPress: () => void };

export function PhotoTile({ photo, width, selected, onPress }: Props) {
  const { i18n } = useTranslation();
  const date = formatPhotoDate(photo.takenAt, i18n.language);
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={date}
      accessibilityState={{ selected }}
      onPress={onPress}
      style={({ pressed }) => [{ width }, styles.tile, pressed && styles.pressed]}
    >
      <PhotoImage
        name={thumbName(photo.id)}
        style={[styles.image, { width, height: (width * 4) / 3 }, selected && styles.selected]}
      />
      <Text style={[styles.date, selected && styles.selectedDate]} numberOfLines={2}>
        {date}
      </Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  tile: { gap: spacing.xs },
  pressed: { opacity: 0.7 },
  image: { borderRadius: radius.sm, borderWidth: 2, borderColor: 'transparent' },
  selected: { borderColor: colors.primary },
  date: { ...typography.caption, fontSize: 11, color: colors.textMuted, textAlign: 'center' },
  selectedDate: { color: colors.text },
});
