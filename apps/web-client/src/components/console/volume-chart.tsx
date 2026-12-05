import { formatMoney } from "@/lib/format";

/**
 * Collected value per day, as a bar chart.
 *
 * Hand-drawn SVG rather than a charting library: this is one series of
 * integer totals, and a dependency that ships axes, tooltips and twelve
 * chart types to render it would cost more than the chart does. The bars are
 * `<div>`s because a bar chart of equal-width columns is a flexbox, and a
 * flexbox already handles the hover and reduced-motion cases for free.
 */
export function VolumeChart({
  points,
  height = 168,
}: {
  points: Array<{ day: string; totalMinor: number }>;
  height?: number;
}) {
  const peak = Math.max(1, ...points.map((point) => point.totalMinor));
  const total = points.reduce((sum, point) => sum + point.totalMinor, 0);

  if (total === 0) {
    return (
      <div
        className="flex items-center justify-center rounded-lg border border-dashed border-border text-sm text-muted-foreground"
        style={{ height }}
      >
        Nothing settled in the last 14 days.
      </div>
    );
  }

  return (
    <div>
      <div
        className="flex items-end gap-1.5 sm:gap-2"
        style={{ height }}
        role="img"
        aria-label={`Daily collected totals for the last ${points.length} days. Peak ${formatMoney(
          peak,
        )}, total ${formatMoney(total)}.`}
      >
        {points.map((point) => {
          const fraction = point.totalMinor / peak;
          return (
            <div
              key={point.day}
              className="group relative flex h-full min-w-0 flex-1 items-end"
              title={`${point.day} — ${formatMoney(point.totalMinor)}`}
            >
              <div
                className="w-full rounded-t-sm bg-brand/85 transition-colors group-hover:bg-brand"
                style={{
                  height: point.totalMinor === 0 ? 2 : `${Math.max(4, fraction * 100)}%`,
                  backgroundColor: point.totalMinor === 0 ? "var(--border)" : undefined,
                }}
              />
            </div>
          );
        })}
      </div>

      <div className="mt-2 flex justify-between font-mono text-[11px] text-muted-foreground">
        <span>{label(points[0]?.day)}</span>
        <span className="tabular-nums">
          peak {formatMoney(peak).replace(/\.\d+$/, "")}
        </span>
        <span>{label(points[points.length - 1]?.day)}</span>
      </div>
    </div>
  );
}

function label(day?: string): string {
  if (!day) return "";
  const [, month, date] = day.split("-");
  return `${date} ${month}`;
}
