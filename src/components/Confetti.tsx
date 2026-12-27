import { useEffect, useMemo, useState } from 'react';
import { AccessibilityInfo, Animated, Easing, Platform, StyleSheet, useWindowDimensions, View } from 'react-native';

import { colors } from '@/theme';

const PIECES = 70;
const DURATION_MS = 3200;

type Piece = {
  color: string;
  size: number;
  round: boolean;
  /** Where the piece flies, as a share of the screen width / height. */
  spread: number;
  rise: number;
  turns: number;
  /** Part of the animation after which the piece starts. */
  delay: number;
};

function createPieces(): Piece[] {
  return Array.from({ length: PIECES }, (_, i) => ({
    color: colors.confetti[i % colors.confetti.length]!,
    size: 6 + Math.random() * 7,
    round: i % 3 === 0,
    spread: Math.random() * 1.2 - 0.6,
    rise: 0.15 + Math.random() * 0.45,
    turns: (Math.random() < 0.5 ? -1 : 1) * (1 + Math.random() * 3),
    delay: Math.random() * 0.12,
  }));
}

/** One burst of confetti over the whole screen. Doesn't block touches; skipped with "reduce motion". */
export function Confetti() {
  const { width, height } = useWindowDimensions();
  const pieces = useMemo(createPieces, []);
  const [progress] = useState(() => new Animated.Value(0));
  const [visible, setVisible] = useState(false);

  useEffect(() => {
    let cancelled = false;
    let animation: Animated.CompositeAnimation | null = null;
    const play = (reduceMotion: boolean) => {
      if (cancelled || reduceMotion) return;
      setVisible(true);
      animation = Animated.timing(progress, {
        toValue: 1,
        duration: DURATION_MS,
        easing: Easing.linear,
        useNativeDriver: Platform.OS !== 'web',
      });
      animation.start(({ finished }) => finished && setVisible(false));
    };
    AccessibilityInfo.isReduceMotionEnabled().then(play, () => play(false));
    return () => {
      cancelled = true;
      animation?.stop();
    };
  }, [progress]);

  if (!visible) return null;
  return (
    <View style={[StyleSheet.absoluteFill, styles.layer]} aria-hidden>
      {pieces.map((piece, i) => {
        const start = piece.delay;
        const top = start + 0.22;
        const x = piece.spread * width;
        return (
          <Animated.View
            key={i}
            style={{
              position: 'absolute',
              left: width / 2,
              top: height * 0.45,
              width: piece.size,
              height: piece.round ? piece.size : piece.size * 1.6,
              borderRadius: piece.round ? piece.size / 2 : 1.5,
              backgroundColor: piece.color,
              opacity: progress.interpolate({
                inputRange: [0, start, start + 0.01, 0.8, 1],
                outputRange: [0, 0, 1, 1, 0],
              }),
              transform: [
                {
                  translateX: progress.interpolate({
                    inputRange: [0, start, top, 1],
                    outputRange: [0, 0, x * 0.75, x],
                  }),
                },
                {
                  // Up quickly, slower near the top, then down past the bottom edge.
                  translateY: progress.interpolate({
                    inputRange: [0, start, start + 0.1, top, top + 0.12, 1],
                    outputRange: [0, 0, -piece.rise * height * 0.75, -piece.rise * height, -piece.rise * height * 0.88, height * 0.6],
                  }),
                },
                {
                  rotate: progress.interpolate({
                    inputRange: [0, 1],
                    outputRange: ['0deg', `${Math.round(piece.turns * 360)}deg`],
                  }),
                },
              ],
            }}
          />
        );
      })}
    </View>
  );
}

const styles = StyleSheet.create({
  layer: { overflow: 'hidden', pointerEvents: 'none' },
});
