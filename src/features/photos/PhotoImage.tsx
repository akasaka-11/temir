import Ionicons from '@expo/vector-icons/Ionicons';
import { useEffect, useState } from 'react';
import { ActivityIndicator, Image, type ImageStyle, type StyleProp, StyleSheet, View } from 'react-native';
import { useTranslation } from 'react-i18next';

import { colors } from '@/theme';

import { photoFileUri } from './photoFiles';

type Props = { name: string; style?: StyleProp<ImageStyle>; resizeMode?: 'cover' | 'contain'; label?: string };

/** Shows a stored picture by its file name. */
export function PhotoImage({ name, style, resizeMode = 'cover', label }: Props) {
  const { t } = useTranslation();
  const [loaded, setLoaded] = useState<{ name: string; uri: string | null } | null>(null);

  useEffect(() => {
    let current = true;
    photoFileUri(name)
      .catch(() => null)
      .then((uri) => current && setLoaded({ name, uri }));
    return () => {
      current = false;
    };
  }, [name]);

  const uri = loaded?.name === name ? loaded.uri : undefined;
  if (uri) {
    return <Image source={{ uri }} style={style} resizeMode={resizeMode} accessibilityLabel={label} />;
  }
  return (
    <View style={[style, styles.placeholder]} accessibilityLabel={uri === null ? t('photos.missing') : undefined}>
      {uri === null ? (
        <Ionicons name="image-outline" size={28} color={colors.textMuted} />
      ) : (
        <ActivityIndicator color={colors.textMuted} />
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  placeholder: { alignItems: 'center', justifyContent: 'center', backgroundColor: colors.surfaceElevated },
});
