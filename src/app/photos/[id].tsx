import { useLocalSearchParams } from 'expo-router';
import { useMemo, useState } from 'react';
import { ScrollView, StyleSheet, Text, TextInput, useWindowDimensions, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { showAlert } from '@/components/alert';
import { Button } from '@/components/Button';
import { EmptyState } from '@/components/EmptyState';
import { db } from '@/db/client';
import { getPhoto, updatePhotoDate } from '@/db/repositories/photos';
import { removePhoto } from '@/features/photos/addPhoto';
import { PhotoImage } from '@/features/photos/PhotoImage';
import { goBack } from '@/lib/navigation';
import { dateToInput, parseDateInput } from '@/lib/photoDates';
import { formatWeight } from '@/lib/units';
import { useSettings } from '@/store/settings';
import { colors, radius, spacing, typography } from '@/theme';

export default function PhotoScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const { t, i18n } = useTranslation();
  const unit = useSettings((state) => state.unit);
  const window = useWindowDimensions();
  const photo = useMemo(() => getPhoto(db, id), [id]);
  const [dateText, setDateText] = useState(photo ? dateToInput(photo.takenAt) : '');
  const [showError, setShowError] = useState(false);

  if (!photo) return <EmptyState icon="image-outline" title={t('photos.notFound')} hint="" />;

  function changeDate(text: string) {
    setDateText(text);
    setShowError(false);
    const takenAt = parseDateInput(text, Date.now());
    if (takenAt !== null) updatePhotoDate(db, id, takenAt);
  }

  function confirmDelete() {
    showAlert(t('photos.deleteTitle'), t('photos.deleteBody'), [
      { text: t('common.cancel'), style: 'cancel' },
      { text: t('common.remove'), style: 'destructive', onPress: () => void remove() },
    ]);
  }

  async function remove() {
    try {
      await removePhoto(id);
      goBack();
    } catch (error) {
      showAlert(t('photos.deleteTitle'), error instanceof Error ? error.message : String(error));
    }
  }

  return (
    <ScrollView style={styles.screen} contentContainerStyle={styles.content} keyboardShouldPersistTaps="handled">
      <PhotoImage
        name={photo.id}
        resizeMode="contain"
        label={dateToInput(photo.takenAt)}
        style={[styles.image, { height: window.height * 0.62 }]}
      />
      <View style={styles.row}>
        <Text style={styles.label}>{t('photos.date')}</Text>
        <TextInput
          accessibilityLabel={t('photos.date')}
          value={dateText}
          onChangeText={changeDate}
          onBlur={() => setShowError(parseDateInput(dateText, Date.now()) === null)}
          placeholder={t('photos.dateFormat')}
          placeholderTextColor={colors.textMuted}
          keyboardType="numbers-and-punctuation"
          maxLength={10}
          style={[styles.input, showError && styles.inputError]}
        />
      </View>
      {showError && <Text style={styles.error}>{t('photos.dateError')}</Text>}
      {photo.bodyWeightKg !== null && (
        <View style={styles.row}>
          <Text style={styles.label}>{t('profile.body.weight')}</Text>
          <Text style={styles.value}>
            {formatWeight(photo.bodyWeightKg, unit, i18n.language)} {t(`units.${unit}`)}
          </Text>
        </View>
      )}
      <Button label={t('photos.delete')} variant="danger" icon="trash-outline" onPress={confirmDelete} />
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: colors.background },
  content: { padding: spacing.lg, gap: spacing.md, paddingBottom: spacing.xxl },
  image: { width: '100%' },
  row: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: spacing.md },
  label: { ...typography.body, color: colors.textMuted },
  value: { ...typography.body, color: colors.text, fontWeight: '600' },
  input: {
    ...typography.body,
    width: 140,
    textAlign: 'center',
    color: colors.text,
    backgroundColor: colors.surface,
    borderRadius: radius.md,
    borderWidth: 1,
    borderColor: colors.surface,
    paddingVertical: spacing.md,
    fontVariant: ['tabular-nums'],
  },
  inputError: { borderColor: colors.danger },
  error: { ...typography.caption, color: colors.danger, textAlign: 'right' },
});
