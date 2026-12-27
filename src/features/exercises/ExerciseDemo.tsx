import { useEffect, useMemo, useState } from 'react';
import { AccessibilityInfo, Image, StyleSheet, View } from 'react-native';

import { frameSequence } from '@/lib/frameSequence';
import { colors, radius, spacing } from '@/theme';

import { getExerciseArt } from './exerciseArt';

/** Large animated drawing of the movement; a still picture when the phone asks for less motion. */
export function ExerciseDemo({ exerciseId, name }: { exerciseId: string; name: string }) {
  const art = getExerciseArt(exerciseId);
  const frames = art?.frames ?? [];
  const steps = useMemo(() => frameSequence(art?.frames.length ?? 0, art?.cyclic ?? false), [art]);
  const [position, setPosition] = useState(0);
  const [reduceMotion, setReduceMotion] = useState(false);

  useEffect(() => {
    let mounted = true;
    void AccessibilityInfo.isReduceMotionEnabled().then((enabled) => {
      if (mounted) setReduceMotion(enabled);
    });
    return () => {
      mounted = false;
    };
  }, []);

  const step = steps[position % steps.length];
  useEffect(() => {
    if (!step || steps.length < 2 || reduceMotion) return;
    const timer = setTimeout(() => setPosition((position + 1) % steps.length), step.ms);
    return () => clearTimeout(timer);
  }, [position, step, steps, reduceMotion]);

  if (!step) return null;

  return (
    <View style={styles.panel} accessible accessibilityRole="image" accessibilityLabel={name}>
      <View style={styles.stage}>
        {/* All frames stay mounted, so switching never flashes while an image loads. */}
        {frames.map((source, index) => (
          <Image
            key={index}
            source={source}
            style={[styles.frame, { opacity: index === step.frame ? 1 : 0 }]}
            resizeMode="contain"
          />
        ))}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  panel: {
    alignItems: 'center',
    padding: spacing.lg,
    borderRadius: radius.lg,
    backgroundColor: colors.surface,
  },
  stage: { width: '100%', maxWidth: 260, aspectRatio: 1 },
  frame: { position: 'absolute', top: 0, left: 0, width: '100%', height: '100%' },
});
