import { useEffect, useState } from 'react';
import { AccessibilityInfo, Image, StyleSheet, View } from 'react-native';

import { colors, radius, spacing } from '@/theme';

import { getExerciseArt } from './exerciseArt';

const FRAME_MS = 1000;

/** Large drawing that switches between the start and the end of the movement. */
export function ExerciseDemo({ exerciseId, name }: { exerciseId: string; name: string }) {
  const frames = getExerciseArt(exerciseId)?.frames ?? [];
  const count = frames.length;
  const [visible, setVisible] = useState(0);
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

  useEffect(() => {
    if (count < 2 || reduceMotion) return;
    const timer = setInterval(() => setVisible((current) => (current + 1) % count), FRAME_MS);
    return () => clearInterval(timer);
  }, [count, reduceMotion]);

  if (count === 0) return null;

  return (
    <View style={styles.panel} accessible accessibilityRole="image" accessibilityLabel={name}>
      <View style={styles.stage}>
        {/* All frames stay mounted, so switching never flashes while an image loads. */}
        {frames.map((source, index) => (
          <Image
            key={index}
            source={source}
            style={[styles.frame, { opacity: index === visible % count ? 1 : 0 }]}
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
