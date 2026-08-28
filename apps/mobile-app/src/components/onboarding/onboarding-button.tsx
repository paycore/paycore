import * as Haptics from 'expo-haptics';
import { Pressable, type PressableProps } from 'react-native';
import Animated, {
  FadeIn,
  FadeOut,
  useAnimatedStyle,
  useSharedValue,
  withSpring,
} from 'react-native-reanimated';

import { ThemedText } from '@/components/themed-text';
import { useTheme } from '@/hooks/use-theme';

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);

/**
 * The primary action: a full-width capsule in the theme's high-contrast
 * colour, so it is black on white and white on black without the caller
 * choosing.
 *
 * The label crossfades when it changes, which keeps the button from appearing
 * to jump when "Continue" becomes "Get started".
 */
export function OnboardingButton({
  label,
  onPress,
  ...rest
}: { label: string; onPress: () => void } & Omit<PressableProps, 'onPress' | 'style'>) {
  const theme = useTheme();
  const pressed = useSharedValue(0);

  const style = useAnimatedStyle(() => ({
    transform: [{ scale: withSpring(1 - pressed.value * 0.03, { damping: 18, stiffness: 260 }) }],
    opacity: withSpring(1 - pressed.value * 0.12),
  }));

  return (
    <AnimatedPressable
      accessibilityRole="button"
      accessibilityLabel={label}
      onPressIn={() => {
        pressed.value = 1;
      }}
      onPressOut={() => {
        pressed.value = 0;
      }}
      onPress={() => {
        if (process.env.EXPO_OS === 'ios') {
          Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Medium);
        }
        onPress();
      }}
      style={[
        {
          height: 56,
          borderRadius: 28,
          backgroundColor: theme.accent,
          alignItems: 'center',
          justifyContent: 'center',
          boxShadow: '0 8px 24px rgba(0, 0, 0, 0.16)',
        },
        style,
      ]}
      {...rest}>
      <Animated.View key={label} entering={FadeIn.duration(180)} exiting={FadeOut.duration(120)}>
        <ThemedText style={{ color: theme.onAccent, fontSize: 17, fontWeight: '600' }}>
          {label}
        </ThemedText>
      </Animated.View>
    </AnimatedPressable>
  );
}
