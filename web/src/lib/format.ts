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
