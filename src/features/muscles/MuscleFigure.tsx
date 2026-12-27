import { Image, StyleSheet, Text, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import type { Muscle } from '@/lib/exerciseMuscles.generated';
import { loadIntensity, type MuscleLoad } from '@/lib/muscleLoad';
import { useSettings } from '@/store/settings';
import { colors, spacing, typography } from '@/theme';

import { MAP_ASPECT, MUSCLE_MAP } from './muscleMap.generated';

const VIEWS = ['front', 'back'] as const;

type Props = {
  load: MuscleLoad;
  /** Number of sets that makes a muscle fully red. */
  target: number;
};

/** The figure from the front and from the back: the more sets a muscle got, the redder it is. */
export function MuscleFigure({ load, target }: Props) {
  const { t } = useTranslation();
  const sex = useSettings((s) => s.sex);
  return (
    <View style={styles.row}>
      {VIEWS.map((view) => (
        <View key={view} style={styles.view}>
          <View style={styles.figure} accessible={false} aria-hidden>
            <Image source={MUSCLE_MAP[sex][view].figure} style={styles.image} resizeMode="contain" />
            {Object.entries(MUSCLE_MAP[sex][view].layers).map(([muscle, source]) => {
              const intensity = loadIntensity(load[muscle as Muscle], target);
              return intensity === 0 ? null : (
                <Image
                  key={muscle}
                  source={source}
                  style={[styles.image, styles.layer, { opacity: intensity }]}
                  resizeMode="contain"
                />
              );
            })}
          </View>
          <Text style={styles.caption}>{t(`muscles.${view}`)}</Text>
        </View>
      ))}
    </View>
  );
}

const styles = StyleSheet.create({
  row: { flexDirection: 'row', justifyContent: 'center', gap: spacing.xl },
  view: { flex: 1, maxWidth: 170, alignItems: 'center', gap: spacing.sm },
  figure: { width: '100%', aspectRatio: MAP_ASPECT },
  image: { width: '100%', height: '100%' },
  layer: { position: 'absolute', top: 0, left: 0 },
  caption: { ...typography.caption, color: colors.textMuted },
});
