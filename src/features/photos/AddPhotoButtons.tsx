import { useState } from 'react';
import { StyleSheet, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { showAlert } from '@/components/alert';
import { Button } from '@/components/Button';
import { useSettings } from '@/store/settings';
import { spacing } from '@/theme';

import { addPhoto } from './addPhoto';

export function AddPhotoButtons() {
  const { t } = useTranslation();
  const [busy, setBusy] = useState(false);

  async function add(source: 'camera' | 'library') {
    setBusy(true);
    try {
      const result = await addPhoto(source, useSettings.getState().bodyWeightKg);
      if (result === 'no-permission') showAlert(t('photos.saveErrorTitle'), t('photos.noCamera'));
    } catch (error) {
      showAlert(t('photos.saveErrorTitle'), error instanceof Error ? error.message : String(error));
    } finally {
      setBusy(false);
    }
  }

  return (
    <View style={styles.row}>
      <Button compact icon="camera-outline" label={t('photos.take')} disabled={busy} onPress={() => add('camera')} />
      <Button
        compact
        variant="secondary"
        icon="images-outline"
        label={t('photos.pick')}
        disabled={busy}
        onPress={() => add('library')}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: 'row', flexWrap: 'wrap', gap: spacing.sm },
});
