import { lang, t } from '@/lib/i18n'

const pad = (n: number) => String(n).padStart(2, '0')

const MONTH_DAY = new Intl.DateTimeFormat(t.number, { month: 'short', day: 'numeric' })

export function dayKey(at: Date): string {
  return `${at.getFullYear()}-${pad(at.getMonth() + 1)}-${pad(at.getDate())}`
}

export function dayShort(ms: number): string {
  const d = new Date(ms)
  return lang === 'en' ? MONTH_DAY.format(d) : `${pad(d.getDate())}/${pad(d.getMonth() + 1)}`
}

export const day = (ms: number): string => `${dayShort(ms)}${lang === 'en' ? ', ' : '/'}${new Date(ms).getFullYear()}`

export function clock(ms: number): string {
  const d = new Date(ms)
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export const time = (ms: number): string => (ms > 0 ? `${day(ms)} ${clock(ms)}` : t.time.unknown)

export const count = (n: number): string => n.toLocaleString(t.number)

export const counted = (label: (n: string, one: boolean) => string, n: number): string => label(count(n), n === 1)

export function short(text: string, max: number): string {
  const chars = [...text.replace(/\s+/g, ' ').trim()]
  return chars.length > max ? `${chars.slice(0, max).join('')}…` : chars.join('')
}

export function duration(ms: number): string {
  const minutes = Math.round(ms / 60_000)
  if (minutes < 60) return t.time.minutes(minutes)
  const hours = Math.floor(minutes / 60)
  if (hours < 48) return minutes % 60 ? `${t.time.hours(hours)} ${t.time.minutes(minutes % 60)}` : t.time.hours(hours)
  return t.time.days(Math.round(hours / 24))
}

const midnight = (at: Date): number => new Date(at.getFullYear(), at.getMonth(), at.getDate()).getTime()

function daysAgo(ms: number): number {
  return Math.round((midnight(new Date()) - midnight(new Date(ms))) / 86_400_000)
}

export function dayLabel(ms: number): string {
  if (ms <= 0) return t.time.unknownDay
  const ago = daysAgo(ms)
  if (ago === 0) return `${t.time.today}, ${day(ms)}`
  if (ago === 1) return `${t.time.yesterday}, ${day(ms)}`
  return `${t.time.weekdays[new Date(ms).getDay()]}, ${day(ms)}`
}

export function when(ms: number): string {
  if (ms <= 0) return ''
  const ago = daysAgo(ms)
  if (ago === 0) return clock(ms)
  if (ago === 1) return `${t.time.yesterday} ${clock(ms)}`
  return new Date(ms).getFullYear() === new Date().getFullYear() ? dayShort(ms) : day(ms)
}

export function span(from: number, to: number): string {
  if (from <= 0 || to <= 0) return time(Math.max(from, to))
  return day(from) === day(to) ? `${day(from)}, ${clock(from)} ${t.to} ${clock(to)}` : `${time(from)} ${t.to} ${time(to)}`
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
