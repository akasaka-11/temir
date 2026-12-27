import { router } from 'expo-router';
import { FlatList, Pressable, StyleSheet, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { EmptyState } from '@/components/EmptyState';
import { ExerciseFilterBar, useExerciseBrowser } from '@/features/exercises/ExerciseBrowser';
import { ExerciseListItem } from '@/features/exercises/ExerciseListItem';
import { colors } from '@/theme';

export default function ExercisesScreen() {
  const { t } = useTranslation();
  const browser = useExerciseBrowser();
  const { exercises } = browser;

  return (
    <View style={styles.screen}>
      <ExerciseFilterBar {...browser} />
      <FlatList
        data={exercises}
        keyExtractor={(item) => item.id}
        renderItem={({ item }) => (
          <Pressable
            accessibilityRole="button"
            onPress={() => router.push({ pathname: '/exercise/[id]', params: { id: item.id } })}
            style={({ pressed }) => pressed && styles.pressed}
          >
            <ExerciseListItem
              exerciseId={item.id}
              name={item.displayName}
              muscleGroup={item.muscleGroup}
              equipment={item.equipment}
              isCustom={item.isCustom}
            />
          </Pressable>
        )}
        keyboardShouldPersistTaps="handled"
        keyboardDismissMode="on-drag"
        contentContainerStyle={exercises.length === 0 && styles.emptyContainer}
        ListEmptyComponent={
          <EmptyState icon="search" title={t('exercises.noResults')} hint={t('exercises.noResultsHint')} />
        }
      />
    </View>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: colors.background },
  emptyContainer: { flexGrow: 1 },
  pressed: { backgroundColor: colors.surface },
});
