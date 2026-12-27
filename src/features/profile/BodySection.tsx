import { useState } from 'react';
import { StyleSheet, Text, TextInput, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { Chip } from '@/components/Chip';
import { BODY_WEIGHT_KG, bodyMassIndex, bodyWeightToInput, HEIGHT_CM, parseBodyWeight, parseHeight } from '@/lib/body';
import { formatWeight } from '@/lib/units';
import { useSettings, type Sex } from '@/store/settings';
import { colors, radius, spacing, typography } from '@/theme';

const SEXES: readonly Sex[] = ['male', 'female'];

type FieldProps = {
  label: string;
  suffix: string;
  initial: string;
  error: string;
  parse: (text: string) => number | null;
  onChange: (value: number | null) => void;
};

/** Saves every valid value at once; an invalid one is reported when the field loses focus. */
function BodyField({ label, suffix, initial, error, parse, onChange }: FieldProps) {
  const [text, setText] = useState(initial);
  const [showError, setShowError] = useState(false);

  function change(next: string) {
    setText(next);
    setShowError(false);
    const value = parse(next);
    if (value !== null || next.trim() === '') onChange(value);
  }

  return (
    <View style={styles.field}>
      <Text style={styles.fieldLabel}>{label}</Text>
      <View style={[styles.box, showError && styles.boxError]}>
        <TextInput
          accessibilityLabel={label}
          value={text}
          onChangeText={change}
          onBlur={() => setShowError(text.trim() !== '' && parse(text) === null)}
          placeholder="—"
          placeholderTextColor={colors.textMuted}
          keyboardType="decimal-pad"
          selectTextOnFocus
          maxLength={6}
          style={styles.input}
        />
        <Text style={styles.suffix}>{suffix}</Text>
      </View>
      {showError && <Text style={styles.error}>{error}</Text>}
    </View>
  );
}

/** Sex picks the figure of the muscle map; weight and height are for calories and the body mass index. */
export function BodySection() {
  const { t, i18n } = useTranslation();
  const { unit, bodyWeightKg, heightCm, sex, setBodyWeightKg, setHeightCm, setSex } = useSettings();
  const lang = i18n.language;

  const bmi = bodyWeightKg !== null && heightCm !== null ? bodyMassIndex(bodyWeightKg, heightCm) : null;

  return (
    <View style={styles.section}>
      <Text style={styles.label}>{t('profile.body.title')}</Text>
      <Text style={styles.fieldLabel}>{t('profile.body.sex')}</Text>
      <View style={styles.fields}>
        {SEXES.map((value) => (
          <Chip
            key={value}
            label={t(`profile.body.${value}`)}
            selected={value === sex}
            onPress={() => setSex(value)}
          />
        ))}
      </View>
      <View style={styles.fields}>
        <BodyField
          key={unit} // rebuild the text after switching kg / lb
          label={t('profile.body.weight')}
          suffix={t(`units.${unit}`)}
          initial={bodyWeightKg === null ? '' : bodyWeightToInput(bodyWeightKg, unit)}
          error={t('profile.body.range', {
            min: formatWeight(Math.ceil(BODY_WEIGHT_KG.min), unit, lang),
            max: formatWeight(BODY_WEIGHT_KG.max, unit, lang),
          })}
          parse={(text) => parseBodyWeight(text, unit)}
          onChange={setBodyWeightKg}
        />
        <BodyField
          label={t('profile.body.height')}
          suffix={t('units.cm')}
          initial={heightCm === null ? '' : String(heightCm)}
          error={t('profile.body.range', { min: HEIGHT_CM.min, max: HEIGHT_CM.max })}
          parse={parseHeight}
          onChange={setHeightCm}
        />
      </View>
      {bmi !== null && (
        <Text style={styles.bmi}>
          {t('profile.body.bmi', {
            value: new Intl.NumberFormat(lang, { minimumFractionDigits: 1 }).format(bmi),
          })}
        </Text>
      )}
      <Text style={styles.hint}>{t('profile.body.hint')}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  section: { gap: spacing.sm },
  label: { ...typography.caption, color: colors.textMuted, textTransform: 'uppercase' },
  hint: { ...typography.caption, color: colors.textMuted },
  bmi: { ...typography.body, color: colors.text },
  fields: { flexDirection: 'row', gap: spacing.sm },
  field: { flex: 1, minWidth: 0, gap: spacing.xs },
  fieldLabel: { ...typography.caption, color: colors.text },
  box: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: spacing.sm,
    paddingHorizontal: spacing.lg,
    borderRadius: radius.md,
    borderWidth: 1,
    borderColor: colors.surface,
    backgroundColor: colors.surface,
  },
  boxError: { borderColor: colors.danger },
  input: {
    ...typography.heading,
    flex: 1,
    minWidth: 0,
    color: colors.text,
    paddingVertical: spacing.md,
    fontVariant: ['tabular-nums'],
  },
  suffix: { ...typography.body, color: colors.textMuted },
  error: { ...typography.caption, color: colors.danger },
});
