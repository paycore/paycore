import { View } from 'react-native';
import Animated, {
  interpolate,
  useAnimatedStyle,
  type SharedValue,
} from 'react-native-reanimated';

import { useTheme } from '@/hooks/use-theme';

const SEGMENT_HEIGHT = 4;
const SEGMENT_WIDTH = 8;
const ACTIVE_WIDTH = 30;

/**
 * Segmented progress that morphs continuously with the swipe rather than
 * snapping on page change, so the indicator tracks the finger.
 */
export function OnboardingProgress({
  count,
  page,
}: {
  count: number;
  /** Fractional page position, driven by the pager's scroll offset. */
  page: SharedValue<number>;
}) {
  return (
    <View style={{ flexDirection: 'row', gap: 6, alignItems: 'center' }}>
      {Array.from({ length: count }, (_, index) => (
        <Segment key={index} index={index} page={page} />
      ))}
    </View>
  );
}

function Segment({ index, page }: { index: number; page: SharedValue<number> }) {
  const theme = useTheme();

  const style = useAnimatedStyle(() => {
    // Distance from this segment to the current position, clamped to one page
    // so a segment two pages away looks the same as one ten pages away.
    const distance = Math.min(Math.abs(page.value - index), 1);

    return {
      width: interpolate(distance, [0, 1], [ACTIVE_WIDTH, SEGMENT_WIDTH]),
      opacity: interpolate(distance, [0, 1], [1, 0.25]),
    };
  });

  return (
    <Animated.View
      style={[
        {
          height: SEGMENT_HEIGHT,
          borderRadius: SEGMENT_HEIGHT / 2,
          backgroundColor: theme.text,
        },
        style,
      ]}
    />
  );
}
