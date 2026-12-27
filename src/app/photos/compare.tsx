import { useState } from 'react';
import { ScrollView, StyleSheet, Text, useWindowDimensions, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { EmptyState } from '@/components/EmptyState';
import { BeforeAfter } from '@/features/photos/BeforeAfter';
import { PhotoTile } from '@/features/photos/PhotoTile';
import { usePhotos } from '@/features/photos/usePhotos';
import { colors, spacing, typography } from '@/theme';

export default function ComparePhotosScreen() {
  const { t } = useTranslation();
  const photos = usePhotos();
  const window = useWindowDimensions();
  const [beforeId, setBeforeId] = useState<string | null>(null);
  const [afterId, setAfterId] = useState<string | null>(null);

  // The first and the latest photo unless the user picks others.
  const before = photos.find((p) => p.id === beforeId) ?? photos[photos.length - 1];
  const after = photos.find((p) => p.id === afterId) ?? photos[0];
  if (!before || !after) {
    return <EmptyState icon="images-outline" title={t('photos.emptyTitle')} hint={t('photos.hint')} />;
  }

  // 3:4 like the phone camera, but leave room for the choice below.
  const width = Math.min(window.width - spacing.lg * 2, window.height * 0.36);
  const strips = [
    { label: t('photos.before'), chosen: before.id, choose: setBeforeId },
    { label: t('photos.after'), chosen: after.id, choose: setAfterId },
  ];

  return (
    <ScrollView style={styles.screen} contentContainerStyle={styles.content}>
      <View style={styles.center}>
        <BeforeAfter before={before} after={after} width={width} height={(width * 4) / 3} />
      </View>
      <Text style={styles.hint}>{t('photos.compareHint')}</Text>
      {strips.map((strip) => (
        <View key={strip.label} style={styles.strip}>
          <Text style={styles.label}>{strip.label}</Text>
          <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.row}>
            {[...photos].reverse().map((photo) => (
              <PhotoTile
                key={photo.id}
                photo={photo}
                width={68}
                selected={photo.id === strip.chosen}
                onPress={() => strip.choose(photo.id)}
              />
            ))}
          </ScrollView>
        </View>
      ))}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: colors.background },
  content: { padding: spacing.lg, gap: spacing.md, paddingBottom: spacing.xxl },
  center: { alignItems: 'center' },
  hint: { ...typography.caption, color: colors.textMuted, textAlign: 'center' },
  strip: { gap: spacing.sm },
  label: { ...typography.caption, color: colors.textMuted, textTransform: 'uppercase' },
  row: { gap: spacing.sm },
});
