const pad = (n: number) => String(n).padStart(2, '0')

export function day(ms: number): string {
  const d = new Date(ms)
  return `${pad(d.getDate())}/${pad(d.getMonth() + 1)}/${d.getFullYear()}`
}

export function clock(ms: number): string {
  const d = new Date(ms)
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export const time = (ms: number): string => (ms > 0 ? `${day(ms)} ${clock(ms)}` : 'không rõ giờ')

export const count = (n: number): string => n.toLocaleString('vi-VN')

export function short(text: string, max: number): string {
  const chars = [...text.replace(/\s+/g, ' ').trim()]
  return chars.length > max ? `${chars.slice(0, max).join('')}…` : chars.join('')
}

export function duration(ms: number): string {
  const minutes = Math.round(ms / 60_000)
  if (minutes < 60) return `${minutes} phút`
  const hours = Math.floor(minutes / 60)
  if (hours < 48) return minutes % 60 ? `${hours} giờ ${minutes % 60} phút` : `${hours} giờ`
  return `${Math.round(hours / 24)} ngày`
}

const WEEKDAYS = ['Chủ nhật', 'Thứ hai', 'Thứ ba', 'Thứ tư', 'Thứ năm', 'Thứ sáu', 'Thứ bảy']

const midnight = (at: Date): number => new Date(at.getFullYear(), at.getMonth(), at.getDate()).getTime()

function daysAgo(ms: number): number {
  return Math.round((midnight(new Date()) - midnight(new Date(ms))) / 86_400_000)
}

export function dayLabel(ms: number): string {
  if (ms <= 0) return 'Không rõ ngày'
  const ago = daysAgo(ms)
  if (ago === 0) return `Hôm nay, ${day(ms)}`
  if (ago === 1) return `Hôm qua, ${day(ms)}`
  return `${WEEKDAYS[new Date(ms).getDay()]}, ${day(ms)}`
}

export function when(ms: number): string {
  if (ms <= 0) return ''
  const ago = daysAgo(ms)
  if (ago === 0) return clock(ms)
  if (ago === 1) return `Hôm qua ${clock(ms)}`
  return new Date(ms).getFullYear() === new Date().getFullYear() ? day(ms).slice(0, 5) : day(ms)
}

export function span(from: number, to: number): string {
  if (from <= 0 || to <= 0) return time(Math.max(from, to))
  return day(from) === day(to) ? `${day(from)}, ${clock(from)} đến ${clock(to)}` : `${time(from)} đến ${time(to)}`
}

export function groupByDay<T>(items: T[], at: (item: T) => number): { key: string; label: string; items: T[] }[] {
  const out: { key: string; label: string; items: T[] }[] = []
  for (const item of items) {
    const ms = at(item)
    const key = ms > 0 ? day(ms) : ''
    const last = out.at(-1)
    if (last?.key === key) last.items.push(item)
    else out.push({ key, label: dayLabel(ms), items: [item] })
  }
  return out
}
