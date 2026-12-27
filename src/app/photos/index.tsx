import { router } from 'expo-router';
import { ScrollView, StyleSheet, Text, useWindowDimensions, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { Button } from '@/components/Button';
import { AddPhotoButtons } from '@/features/photos/AddPhotoButtons';
import { PhotoTile } from '@/features/photos/PhotoTile';
import { usePhotos } from '@/features/photos/usePhotos';
import { colors, spacing, typography } from '@/theme';

const COLUMNS = 3;
const MAX_WIDTH = 600;

export default function PhotosScreen() {
  const { t } = useTranslation();
  const photos = usePhotos();
  const width = Math.min(useWindowDimensions().width, MAX_WIDTH);
  const tile = Math.floor((width - spacing.lg * 2 - spacing.sm * (COLUMNS - 1)) / COLUMNS);

  return (
    <ScrollView style={styles.screen} contentContainerStyle={styles.content}>
      <AddPhotoButtons />
      {photos.length > 1 && (
        <Button icon="git-compare-outline" label={t('photos.compare')} onPress={() => router.push('/photos/compare')} />
      )}
      {photos.length === 0 && <Text style={styles.title}>{t('photos.emptyTitle')}</Text>}
      <View style={styles.grid}>
        {photos.map((photo) => (
          <PhotoTile
            key={photo.id}
            photo={photo}
            width={tile}
            onPress={() => router.push({ pathname: '/photos/[id]', params: { id: photo.id } })}
          />
        ))}
      </View>
      <Text style={styles.muted}>{t('photos.hint')}</Text>
      <Text style={styles.muted}>{t('photos.privacy')}</Text>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: colors.background },
  content: { padding: spacing.lg, gap: spacing.lg, paddingBottom: spacing.xxl },
  title: { ...typography.heading, color: colors.text },
  grid: { flexDirection: 'row', flexWrap: 'wrap', columnGap: spacing.sm, rowGap: spacing.md },
  muted: { ...typography.caption, color: colors.textMuted },
});
