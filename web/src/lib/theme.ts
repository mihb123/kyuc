import { useSyncExternalStore } from 'react'
import { read, write } from '@/lib/storage'

const KEY = 'kyuc:theme'
export const THEMES = ['system', 'light', 'dark'] as const
export type Theme = (typeof THEMES)[number]

const system = window.matchMedia('(prefers-color-scheme: dark)')
const listeners = new Set<() => void>()
let current: Theme = THEMES.find((t) => t === read(KEY)) ?? 'system'

function apply(): void {
  const dark = current === 'dark' || (current === 'system' && system.matches)
  document.documentElement.classList.toggle('dark', dark)
  document.documentElement.style.colorScheme = dark ? 'dark' : 'light'
}

export function startTheme(): void {
  apply()
  system.addEventListener('change', apply)
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function setTheme(theme: Theme): void {
  current = theme
  write(KEY, theme)
  apply()
  for (const listener of listeners) listener()
}

export const useTheme = (): Theme => useSyncExternalStore(subscribe, () => current)
