import { useMutation, useQueryClient } from '@tanstack/react-query'
import { type FormEvent, useEffect, useState } from 'react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { auth } from '@/lib/api'
import type { Me } from '@/lib/api-types'
import { t } from '@/lib/i18n'

function browser(): string {
  const agent = navigator.userAgent
  const known: [string, string][] = [['Edg/', 'Edge'], ['Firefox/', 'Firefox'], ['Chrome/', 'Chrome'], ['CriOS/', 'Chrome'], ['Safari/', 'Safari']]
  return known.find(([mark]) => agent.includes(mark))?.[1] ?? t.account.browser
}

export function LoginPage({ me }: { me: Me }) {
  const [token, setToken] = useState('')
  const client = useQueryClient()
  const login = useMutation({
    mutationFn: (secret: string) => auth.login(browser(), secret || undefined),
    onSuccess: (next) => client.setQueryData(['me'], next),
  })
  useEffect(() => {
    document.title = `${t.account.login} · kyuc`
  }, [])
  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (token.trim()) login.mutate(token.trim())
  }
  return (
    <main className="flex min-h-dvh items-center justify-center p-4">
      <div className="flex w-full max-w-sm flex-col gap-5 rounded-xl border bg-card p-6">
        <div className="flex flex-col gap-1.5">
          <img src="/icon.svg" alt="" className="mb-2 size-8" />
          <h1 className="font-semibold text-xl tracking-tight">{t.account.loginTitle}</h1>
          {me.guest && <p className="text-muted-foreground text-sm wrap-anywhere">{t.account.device(me.guest)}</p>}
        </div>
        {login.isError && (
          <Alert variant="error">
            <AlertDescription className="wrap-anywhere">{login.error.message}</AlertDescription>
          </Alert>
        )}
        {me.allowed && (
          <Button size="lg" disabled={login.isPending} onClick={() => login.mutate('')}>
            {t.account.withTailscale}
          </Button>
        )}
        <form onSubmit={submit} className="flex flex-col gap-2">
          <Label htmlFor="token">{me.allowed ? t.account.orToken : t.account.token}</Label>
          <Input id="token" type="password" autoComplete="current-password" placeholder="kyuc_…" value={token} onChange={(event) => setToken(event.currentTarget.value)} />
          <Button type="submit" variant={me.allowed ? 'outline' : 'default'} disabled={login.isPending || !token.trim()}>
            {t.account.withToken}
          </Button>
          <p className="text-muted-foreground text-xs">
            {t.account.howToToken} <code className="font-mono">kyuc token create web</code>
          </p>
        </form>
      </div>
    </main>
  )
}
