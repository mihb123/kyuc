import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { CheckIcon, CopyIcon } from 'lucide-react'
import { type FormEvent, useState } from 'react'
import { PageHeader, Panel } from '@/components/shared/page'
import { Failed, Loaded } from '@/components/shared/state'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { auth } from '@/lib/api'
import type { Me, Token } from '@/lib/api-types'
import { time } from '@/lib/format'
import { t } from '@/lib/i18n'

function Copyable({ text }: { text: string }) {
  const [copied, setCopied] = useState(false)
  const copy = () => {
    void navigator.clipboard.writeText(text).then(() => {
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    })
  }
  return (
    <div className="flex items-center gap-2 rounded-lg border bg-muted px-3 py-1.5">
      <code className="min-w-0 flex-1 font-mono text-[0.8125rem] wrap-anywhere">{text}</code>
      <Button size="icon-sm" variant="ghost" aria-label={copied ? t.account.copied : t.account.copy} onClick={copy}>
        {copied ? <CheckIcon /> : <CopyIcon />}
      </Button>
    </div>
  )
}

function AddMachine() {
  return (
    <Panel title={t.account.addMachine} description={t.account.addMachineHint}>
      <div className="flex flex-col gap-3 text-sm">
        <div className="flex flex-col gap-1.5">
          <span>{t.account.withoutKyuc}</span>
          <Copyable text={`curl -fsSL ${window.location.origin}/install.sh | sh`} />
        </div>
        <div className="flex flex-col gap-1.5">
          <span>{t.account.withKyuc}</span>
          <Copyable text="kyuc login" />
        </div>
      </div>
    </Panel>
  )
}

function CreateToken() {
  const [name, setName] = useState('')
  const client = useQueryClient()
  const create = useMutation({
    mutationFn: auth.create,
    onSuccess: () => {
      setName('')
      void client.invalidateQueries({ queryKey: ['tokens'] })
    },
  })
  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (name.trim()) create.mutate(name.trim())
  }
  return (
    <Panel title={t.account.create} description={t.account.createHint}>
      <form onSubmit={submit} className="flex gap-2">
        <Input aria-label={t.account.tokenName} placeholder={t.account.tokenExample} value={name} onChange={(event) => setName(event.currentTarget.value)} />
        <Button type="submit" disabled={create.isPending || !name.trim()}>
          {t.account.createButton}
        </Button>
      </form>
      {create.isError && <p className="mt-3 text-destructive-foreground text-sm">{create.error.message}</p>}
      {create.data && (
        <div className="mt-3 flex flex-col gap-1.5 text-sm">
          <span>{t.account.once}</span>
          <Copyable text={create.data.token} />
        </div>
      )}
    </Panel>
  )
}

function Row({ token: item, mine }: { token: Token; mine: boolean }) {
  const client = useQueryClient()
  const [sure, setSure] = useState(false)
  const revoke = useMutation({ mutationFn: () => auth.revoke(item.id), onSuccess: () => client.invalidateQueries({ queryKey: [mine ? 'me' : 'tokens'] }) })
  return (
    <li className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 px-2.5 py-2.5">
      <div className="flex min-w-0 flex-col gap-0.5">
        <span className="flex flex-wrap items-center gap-2 font-medium text-sm wrap-anywhere">
          {item.name}
          <Badge variant="outline">{item.kind === 'browser' ? t.account.browser : t.account.machine}</Badge>
          {mine && <Badge variant="secondary">{t.account.current}</Badge>}
        </span>
        <span className="text-muted-foreground text-xs wrap-anywhere">{[item.owner, t.account.lastUsed(time(item.used_at))].filter(Boolean).join(', ')}</span>
      </div>
      <Button size="sm" variant={sure ? 'destructive' : 'outline'} disabled={revoke.isPending} onBlur={() => setSure(false)} onClick={() => (sure ? revoke.mutate() : setSure(true))}>
        {sure ? t.account.revokeSure : t.account.revoke}
      </Button>
      {revoke.isError && (
        <div className="w-full">
          <Failed error={revoke.error} retry={() => revoke.mutate()} />
        </div>
      )}
    </li>
  )
}

export function DevicesPage({ me }: { me: Me }) {
  const query = useQuery({ queryKey: ['tokens'], queryFn: ({ signal }) => auth.tokens(signal) })
  return (
    <>
      <PageHeader title={t.account.devices} description={[me.name, me.owner].filter(Boolean).join(', ')} />
      <div className="grid gap-4 md:grid-cols-2">
        <AddMachine />
        <CreateToken />
      </div>
      <Loaded query={query}>
        {(items) => (
          <Panel title={t.account.signedIn} count={String(items.length)} flush>
            <ul className="flex flex-col divide-y">
              {items.map((item) => (
                <Row key={item.id} token={item} mine={item.id === me.token} />
              ))}
            </ul>
          </Panel>
        )}
      </Loaded>
    </>
  )
}
