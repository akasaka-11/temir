import { useLiveQuery } from 'drizzle-orm/expo-sqlite';
import * as Clipboard from 'expo-clipboard';
import { router } from 'expo-router';
import { useMemo, useState } from 'react';
import { ScrollView, StyleSheet, Text, TextInput, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { showAlert } from '@/components/alert';
import { Button } from '@/components/Button';
import { db } from '@/db/client';
import { selectExercises } from '@/db/repositories/exercises';
import { saveRoutines } from '@/db/repositories/routines';
import { ImportPreview } from '@/features/routines/ImportPreview';
import { buildAiPrompt, buildImportExample, toImportExercises } from '@/features/routines/importPrompt';
import { describeError } from '@/lib/errors';
import { parseRoutineText } from '@/lib/routineImport';
import { useSettings } from '@/store/settings';
import { colors, radius, spacing, typography } from '@/theme';

/** Creates templates from text written by an AI chat: copy the request, paste the answer. */
export default function ImportRoutinesScreen() {
  const { t } = useTranslation();
  const unit = useSettings((state) => state.unit);
  const { data: exercises } = useLiveQuery(selectExercises(db));
  const [text, setText] = useState('');
  const [copied, setCopied] = useState(false);

  const result = useMemo(
    () =>
      parseRoutineText(text, {
        exercises: toImportExercises(exercises),
        unit,
        defaultName: t('workout.defaultName'),
      }),
    [text, exercises, unit, t],
  );
  const count = result.routines.length;

  async function copyPrompt() {
    try {
      await Clipboard.setStringAsync(buildAiPrompt(exercises, unit, t));
      setCopied(true);
    } catch {
      showAlert(t('routineImport.copyFailed'));
    }
  }

  async function paste() {
    try {
      const pasted = await Clipboard.getStringAsync();
      if (pasted) setText(pasted);
    } catch {
      // The browser may refuse clipboard access; the field itself still accepts a paste.
      showAlert(t('routineImport.pasteFailedTitle'), t('routineImport.pasteFailedBody'));
    }
  }

  function save() {
    try {
      saveRoutines(
        db,
        result.routines.map(({ name, items }) => ({ id: null, name, notes: '', items })),
      );
    } catch (error) {
      showAlert(t('routines.saveErrorTitle'), describeError(error));
      return;
    }
    router.dismissTo('/');
    showAlert(t('templates.copied'), result.routines.map((routine) => routine.name).join('\n'));
  }

  return (
    <ScrollView
      style={styles.screen}
      contentContainerStyle={styles.content}
      keyboardShouldPersistTaps="handled"
      automaticallyAdjustKeyboardInsets
    >
      <View style={styles.step}>
        <Text style={styles.title}>{t('routineImport.copyTitle')}</Text>
        <Text style={styles.hint}>{t('routineImport.copyHint')}</Text>
        <Button
          label={t(copied ? 'routineImport.copied' : 'routineImport.copy')}
          icon={copied ? 'checkmark' : 'copy-outline'}
          variant={copied ? 'secondary' : 'primary'}
          onPress={() => void copyPrompt()}
        />
        <Text style={styles.label}>{t('routineImport.format')}</Text>
        <Text style={styles.hint}>{t('routineImport.columns', { unit: t(`units.${unit}`) })}</Text>
        <Text selectable style={styles.example}>
          {buildImportExample(t)}
        </Text>
      </View>

      <View style={styles.step}>
        <Text style={styles.title}>{t('routineImport.pasteTitle')}</Text>
        <Button
          label={t('routineImport.paste')}
          icon="clipboard-outline"
          variant="secondary"
          onPress={() => void paste()}
        />
        <TextInput
          value={text}
          onChangeText={setText}
          placeholder={t('routineImport.placeholder')}
          placeholderTextColor={colors.textMuted}
          accessibilityLabel={t('routineImport.pasteTitle')}
          style={styles.input}
          multiline
          autoCapitalize="none"
          autoCorrect={false}
        />
      </View>

      {text.trim() !== '' && <ImportPreview result={result} unit={unit} />}
      {count > 0 && <Button label={t('routineImport.save', { count })} onPress={save} />}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: colors.background },
  content: { padding: spacing.lg, gap: spacing.xl, paddingBottom: spacing.xxl },
  step: { gap: spacing.md },
  title: { ...typography.heading, color: colors.text },
  hint: { ...typography.caption, lineHeight: 18, color: colors.textMuted },
  label: { ...typography.caption, color: colors.textMuted, textTransform: 'uppercase' },
  example: {
    ...typography.caption,
    lineHeight: 20,
    color: colors.text,
    backgroundColor: colors.surface,
    borderRadius: radius.md,
    padding: spacing.md,
  },
  input: {
    ...typography.body,
    height: 180,
    color: colors.text,
    backgroundColor: colors.surface,
    borderRadius: radius.md,
    padding: spacing.md,
    textAlignVertical: 'top',
  },
});
