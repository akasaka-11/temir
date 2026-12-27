import Ionicons from '@expo/vector-icons/Ionicons';
import { useRef, useState } from 'react';
import { type GestureResponderEvent, PanResponder, StyleSheet, Text, View, type ViewStyle } from 'react-native';
import { useTranslation } from 'react-i18next';

import type { ProgressPhoto } from '@/db/schema';
import { colors, radius, spacing, typography } from '@/theme';

import { PhotoImage } from './PhotoImage';

type Props = { before: ProgressPhoto; after: ProgressPhoto; width: number; height: number };

const STEP = 0.1;
// The browser must not scroll the page while the line is dragged (web only, unknown to native types).
const NO_TOUCH_SCROLL = { touchAction: 'none' } as ViewStyle;

/** Two photos on top of each other with a draggable line: the earlier one is on the left. */
export function BeforeAfter({ before, after, width, height }: Props) {
  const { t } = useTranslation();
  const [split, setSplit] = useState(0.5);
  const size = useRef({ width, startX: 0 });
  size.current.width = width;

  const [responder] = useState(() => {
    const move = (pageX: number) =>
      setSplit(Math.min(1, Math.max(0, (pageX - size.current.startX) / size.current.width)));
    return PanResponder.create({
      onStartShouldSetPanResponder: () => true,
      onMoveShouldSetPanResponder: () => true,
      onPanResponderTerminationRequest: () => false,
      onPanResponderGrant: (event: GestureResponderEvent) => {
        // The children ignore touches, so locationX is measured from the left edge of the photo.
        size.current.startX = event.nativeEvent.pageX - event.nativeEvent.locationX;
        move(event.nativeEvent.pageX);
      },
      onPanResponderMove: (event: GestureResponderEvent) => move(event.nativeEvent.pageX),
    });
  });

  const image = { width, height };
  return (
    <View
      {...responder.panHandlers}
      accessible
      accessibilityRole="adjustable"
      accessibilityLabel={t('photos.slider')}
      accessibilityValue={{ min: 0, max: 100, now: Math.round(split * 100) }}
      accessibilityActions={[{ name: 'increment' }, { name: 'decrement' }]}
      onAccessibilityAction={(event) => {
        const step = event.nativeEvent.actionName === 'increment' ? STEP : -STEP;
        setSplit((value) => Math.min(1, Math.max(0, value + step)));
      }}
      style={[styles.frame, image, NO_TOUCH_SCROLL]}
    >
      <View style={[StyleSheet.absoluteFill, styles.passive]}>
        <PhotoImage name={after.id} style={image} />
        <View style={[styles.left, { width: width * split, height }]}>
          <PhotoImage name={before.id} style={image} />
        </View>
        <View style={[styles.line, { left: width * split - 1, height }]} />
        <View style={[styles.handle, { left: width * split - 18, top: height / 2 - 18 }]}>
          <Ionicons name="code-outline" size={20} color={colors.primaryText} />
        </View>
        <Text style={[styles.tag, styles.tagLeft]}>{t('photos.before')}</Text>
        <Text style={[styles.tag, styles.tagRight]}>{t('photos.after')}</Text>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  frame: { borderRadius: radius.lg, overflow: 'hidden', backgroundColor: colors.surface },
  passive: { pointerEvents: 'none' },
  left: { position: 'absolute', top: 0, left: 0, overflow: 'hidden' },
  line: { position: 'absolute', top: 0, width: 2, backgroundColor: colors.primary },
  handle: {
    position: 'absolute',
    width: 36,
    height: 36,
    borderRadius: 18,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.primary,
  },
  tag: {
    ...typography.caption,
    position: 'absolute',
    top: spacing.md,
    fontWeight: '600',
    color: colors.text,
    paddingHorizontal: spacing.sm,
    paddingVertical: spacing.xs,
    borderRadius: radius.sm,
    overflow: 'hidden',
    backgroundColor: 'rgba(0, 0, 0, 0.6)',
  },
  tagLeft: { left: spacing.md },
  tagRight: { right: spacing.md },
});
