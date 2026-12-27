import Ionicons from '@expo/vector-icons/Ionicons';
import { useLiveQuery } from 'drizzle-orm/expo-sqlite';
import { useMemo } from 'react';
import { StyleSheet, Text, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { db } from '@/db/client';
import { selectFinishedWorkouts } from '@/db/repositories/workouts';
import { currentWeekDays } from '@/lib/stats';
import { colors, radius, spacing, typography } from '@/theme';

/** The current week, Monday to Sunday, with trained days filled in. */
export function WeekStrip() {
  const { t, i18n } = useTranslation();
  const { data } = useLiveQuery(selectFinishedWorkouts(db));
  const days = useMemo(() => currentWeekDays(data.map((w) => w.startedAt), Date.now()), [data]);
  const total = days.reduce((sum, day) => sum + day.workouts, 0);
  const weekday = new Intl.DateTimeFormat(i18n.language, { weekday: 'short' });

  return (
    <View style={styles.card}>
      <View style={styles.header}>
        <Text style={styles.title}>{t('profile.stats.thisWeek')}</Text>
        <Text style={styles.total}>{t('profile.progress.sessions', { count: total })}</Text>
      </View>
      <View style={styles.days}>
        {days.map((day) => {
          const trained = day.workouts > 0;
          return (
            <View key={day.start} style={styles.day}>
              <Text style={[styles.weekday, day.isToday && styles.today]} numberOfLines={1}>
                {weekday.format(new Date(day.start))}
              </Text>
              <View style={[styles.dot, trained && styles.dotTrained, day.isToday && styles.dotToday]}>
                {trained ? (
                  <Ionicons name="checkmark" size={18} color={colors.primaryText} />
                ) : (
                  <Text style={[styles.date, day.isToday && styles.today]}>{new Date(day.start).getDate()}</Text>
                )}
              </View>
            </View>
          );
        })}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  card: { gap: spacing.lg, padding: spacing.lg, borderRadius: radius.lg, backgroundColor: colors.surface },
  header: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: spacing.sm },
  title: { ...typography.body, color: colors.text, fontWeight: '600' },
  total: { ...typography.caption, color: colors.textMuted },
  days: { flexDirection: 'row', justifyContent: 'space-between' },
  day: { flex: 1, alignItems: 'center', gap: spacing.sm },
  weekday: { ...typography.caption, fontSize: 12, color: colors.textMuted },
  today: { color: colors.text, fontWeight: '700' },
  dot: {
    width: 34,
    height: 34,
    borderRadius: 17,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.surfaceElevated,
  },
  dotTrained: { backgroundColor: colors.primary },
  dotToday: { borderWidth: 1.5, borderColor: colors.primary },
  date: { ...typography.caption, color: colors.textMuted, fontVariant: ['tabular-nums'] },
});
