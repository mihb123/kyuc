import type { RangeView } from '@/lib/api-types'

export interface Scale {
  at: (ms: number) => number
  ticks: { left: number; ms: number }[]
  folded: boolean
}

const TICKS = [0, 0.25, 0.5, 0.75, 1]
const MIN_GAP = 30 * 60_000

export function moments(v: RangeView): number[] {
  const all = [
    v.start,
    v.end,
    ...v.commits.map((c) => c.at),
    ...(v.decisions ?? []).map((d) => d.CreatedAt),
    ...v.sessions.flatMap((s) => [s.first_at, s.last_at, ...s.messages.map((m) => m.TS)]),
  ]
  return [...new Set(all.filter((ms) => ms >= v.start && ms <= v.end))].toSorted((a, b) => a - b)
}

export function buildScale(points: number[], fold: boolean): Scale {
  const start = points[0] ?? 0
  const end = points.at(-1) ?? start
  const cap = fold ? Math.max(MIN_GAP, (end - start) * 0.02) : Number.POSITIVE_INFINITY
  const marks = [{ ms: start, pos: 0 }]
  let pos = 0
  let folded = false
  for (let i = 1; i < points.length; i++) {
    const gap = (points[i] ?? 0) - (points[i - 1] ?? 0)
    if (gap > cap) folded = true
    pos += Math.min(gap, cap)
    marks.push({ ms: points[i] ?? 0, pos })
  }
  const width = Math.max(1, pos)

  const locate = (value: number, key: 'ms' | 'pos', other: 'ms' | 'pos'): number => {
    let low = 0
    let high = marks.length - 1
    while (high - low > 1) {
      const middle = (low + high) >> 1
      if ((marks[middle]?.[key] ?? 0) <= value) low = middle
      else high = middle
    }
    const a = marks[low]
    const b = marks[high]
    if (!a || !b || a[key] === b[key]) return a?.[other] ?? 0
    const share = Math.min(1, Math.max(0, (value - a[key]) / (b[key] - a[key])))
    return a[other] + share * (b[other] - a[other])
  }

  return {
    at: (ms) => (locate(ms, 'ms', 'pos') / width) * 100,
    ticks: TICKS.map((share) => ({ left: share * 100, ms: locate(share * width, 'pos', 'ms') })),
    folded,
  }
}
