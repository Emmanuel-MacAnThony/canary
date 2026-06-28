"use client";

import { type PingResult } from "@/lib/api";

export function ResponseChart({ results }: { results: PingResult[] }) {
  const chronological = [...results].reverse();
  const reachable = chronological.filter((r) => r.reachable && r.response_time_ms > 0);

  if (reachable.length < 2) {
    return (
      <div className="flex h-24 items-center justify-center text-sm text-muted-foreground">
        Not enough data yet
      </div>
    );
  }

  const W = 600;
  const H = 80;
  const PAD_X = 2;
  const PAD_Y = 6;

  const times = reachable.map((r) => r.response_time_ms);
  const min = Math.min(...times);
  const max = Math.max(...times);
  const range = max - min || 1;

  const toX = (i: number) =>
    PAD_X + (i / (reachable.length - 1)) * (W - PAD_X * 2);
  const toY = (v: number) =>
    H - PAD_Y - ((v - min) / range) * (H - PAD_Y * 2);

  const points = reachable
    .map((r, i) => `${toX(i)},${toY(r.response_time_ms)}`)
    .join(" ");

  const areaPoints =
    `${PAD_X},${H} ` +
    reachable
      .map((r, i) => `${toX(i)},${toY(r.response_time_ms)}`)
      .join(" ") +
    ` ${toX(reachable.length - 1)},${H}`;

  const avg = Math.round(times.reduce((a, b) => a + b, 0) / times.length);
  const latest = times[times.length - 1];

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between text-xs text-muted-foreground">
        <span>
          min <span className="text-foreground font-medium">{min}ms</span>
        </span>
        <span>
          avg <span className="text-foreground font-medium">{avg}ms</span>
        </span>
        <span>
          max <span className="text-foreground font-medium">{max}ms</span>
        </span>
        <span>
          latest <span className="text-foreground font-medium">{latest}ms</span>
        </span>
      </div>

      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="w-full h-24"
        preserveAspectRatio="none"
      >
        <defs>
          <linearGradient id="chartGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#5EEAD4" stopOpacity="0.18" />
            <stop offset="100%" stopColor="#5EEAD4" stopOpacity="0" />
          </linearGradient>
        </defs>
        <polygon points={areaPoints} fill="url(#chartGrad)" />
        <polyline
          points={points}
          fill="none"
          stroke="#5EEAD4"
          strokeWidth="1.5"
          strokeLinejoin="round"
          strokeLinecap="round"
        />
        {/* latest dot */}
        <circle
          cx={toX(reachable.length - 1)}
          cy={toY(reachable[reachable.length - 1].response_time_ms)}
          r="3"
          fill="#5EEAD4"
        />
      </svg>
    </div>
  );
}
