// SVG line chart of one sensor series.

import type { Point } from '@simon/shared';
import { useState } from 'react';
import { View } from 'react-native';
import Svg, { Defs, Line, LinearGradient, Path, Stop } from 'react-native-svg';
import { AppText } from '@/components/ui/AppText';
import { chartGeometry } from '@/lib/chart-path';
import { colors, radius, shadow, space } from '@/lib/theme';

type Props = { title: string; unit: string; points: Point[]; color: string; yMax?: number; current?: string };

const HEIGHT = 150;
const time = (t: number) => new Date(t).toLocaleTimeString('es-CO', { hour: '2-digit', minute: '2-digit' });

export function LineChart({ title, unit, points, color, yMax, current }: Props) {
  const [width, setWidth] = useState(0);
  const g = chartGeometry(points, width, HEIGHT, yMax);
  const gradientId = `fill-${title}`;

  return (
    <View testID={`chart-${title}`} style={{ backgroundColor: colors.surface, borderRadius: radius.lg, padding: space.lg, gap: space.md, ...shadow }}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'flex-end' }}>
        <View>
          <AppText variant="label" color={colors.textMuted}>{title}</AppText>
          {current && <AppText variant="title">{current}</AppText>}
        </View>
        <AppText variant="caption" color={colors.textSubtle}>{points.length} lecturas</AppText>
      </View>

      {points.length === 0 ? (
        <View style={{ height: HEIGHT, alignItems: 'center', justifyContent: 'center' }}>
          <AppText variant="label" color={colors.textSubtle}>Sin datos en este rango</AppText>
        </View>
      ) : (
        <View>
          <View style={{ height: HEIGHT }} onLayout={(e) => setWidth(e.nativeEvent.layout.width)}>
            {width > 0 && (
              <Svg width={width} height={HEIGHT}>
                <Defs>
                  <LinearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
                    <Stop offset="0" stopColor={color} stopOpacity={0.22} />
                    <Stop offset="1" stopColor={color} stopOpacity={0} />
                  </LinearGradient>
                </Defs>
                {[0, 0.5, 1].map((f) => (
                  <Line key={f} x1={0} x2={width} y1={f * (HEIGHT - 1) + 0.5} y2={f * (HEIGHT - 1) + 0.5}
                    stroke={colors.divider} strokeWidth={1} strokeDasharray={f === 1 ? undefined : '4 4'} />
                ))}
                {g.areas.map((d, i) => <Path key={`a${i}`} d={d} fill={`url(#${gradientId})`} />)}
                {g.paths.map((d, i) => (
                  <Path key={`l${i}`} d={d} stroke={color} strokeWidth={2} fill="none" strokeLinejoin="round" strokeLinecap="round" />
                ))}
              </Svg>
            )}
            <AppText variant="caption" color={colors.textSubtle} style={{ position: 'absolute', top: 2, left: 0 }}>
              {Math.round(g.yTop)} {unit}
            </AppText>
          </View>
          <View style={{ flexDirection: 'row', justifyContent: 'space-between', marginTop: 6 }}>
            <AppText variant="caption" color={colors.textSubtle}>{time(g.tStart)}</AppText>
            <AppText variant="caption" color={colors.textSubtle}>{time(g.tEnd)}</AppText>
          </View>
        </View>
      )}
    </View>
  );
}
