import { read, write } from '@/lib/storage'
import { en } from '@/locales/en'
import { vi } from '@/locales/vi'

const KEY = 'kyuc:lang'
export const LANGS = ['vi', 'en'] as const
export type Lang = (typeof LANGS)[number]

const known = (name: string | null): Lang | undefined => LANGS.find((l) => l === name)

export const lang: Lang = known(read(KEY)) ?? known(document.documentElement.lang) ?? 'vi'
export const t = lang === 'en' ? en : vi

document.documentElement.lang = lang

export function setLang(next: Lang): void {
  if (next === lang) return
  write(KEY, next)
  window.location.reload()
}
