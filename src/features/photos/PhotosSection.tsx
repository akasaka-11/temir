import { router } from 'expo-router';
import { ScrollView, StyleSheet, Text, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { Button } from '@/components/Button';
import { isPhotoDue } from '@/lib/photoDates';
import { colors, radius, spacing, typography } from '@/theme';

import { AddPhotoButtons } from './AddPhotoButtons';
import { PhotoTile } from './PhotoTile';
import { usePhotos } from './usePhotos';

const SHOWN = 6;

/** Latest progress photos in the profile. */
export function PhotosSection() {
  const { t } = useTranslation();
  const photos = usePhotos();

  return (
    <View style={styles.card}>
      <Text style={styles.label}>{t('photos.title')}</Text>
      {photos.length === 0 ? (
        <Text style={styles.muted}>
          {t('photos.hint')} {t('photos.privacy')}
        </Text>
      ) : (
        <>
          {isPhotoDue(photos[0]?.takenAt, Date.now()) && <Text style={styles.text}>{t('photos.due')}</Text>}
          <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={styles.strip}>
            {photos.slice(0, SHOWN).map((photo) => (
              <PhotoTile
                key={photo.id}
                photo={photo}
                width={84}
                onPress={() => router.push({ pathname: '/photos/[id]', params: { id: photo.id } })}
              />
            ))}
          </ScrollView>
        </>
      )}
      <AddPhotoButtons />
      {photos.length > 0 && (
        <View style={styles.row}>
          <Button
            compact
            variant="secondary"
            icon="grid-outline"
            label={t('photos.open')}
            onPress={() => router.push('/photos')}
          />
          {photos.length > 1 && (
            <Button
              compact
              variant="secondary"
              icon="git-compare-outline"
              label={t('photos.compare')}
              onPress={() => router.push('/photos/compare')}
            />
          )}
        </View>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  card: { backgroundColor: colors.surface, borderRadius: radius.lg, padding: spacing.lg, gap: spacing.md },
  label: { ...typography.caption, color: colors.textMuted, textTransform: 'uppercase' },
  muted: { ...typography.caption, color: colors.textMuted },
  text: { ...typography.body, color: colors.text },
  strip: { gap: spacing.sm },
  row: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm },
});
