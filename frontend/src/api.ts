import { useEffect, useRef, useState } from 'react'
import { t } from './i18n'

export type Kind = 'direct' | 'interface' | 'v2ray' | 'openvpn' | 'fortinet' | 'openconnect' | 'wireguard' | 'netbird'
export type Exit = {
  id: string; name: string; color: number; kind: Kind; on: boolean; autoInternal: boolean
  dns?: string; interface?: string; server?: string; protocol?: string; username?: string; group?: string; trustedPin?: string
  password?: string; totp?: string; link?: string; config?: string
  has?: Record<string, boolean>
  sub?: string; gone?: boolean
  asksCode?: boolean
}
/** An address that gives a list of V2Ray servers. */
export type Subscription = { id: string; name: string; host: string; updated: string; error?: string; used?: number; total?: number; expires?: string }
export type AppRef = { name: string; path: string }
export type Rule = { id: string; name?: string; on: boolean; apps: AppRef[]; sites: string[]; lists?: string[]; both?: boolean; exit: string }
/** A ready list of sites. The service downloads new ones from the repository. */
export type SiteList = { id: string; group: string; name: { fa: string; en: string }; about: string[]; exit?: 'direct' | 'block'; sites: string[] }
export type Lists = { version: string; checked?: string; lists: SiteList[] }
export type State = { on: boolean; exits: Exit[]; subs: Subscription[]; rules: Rule[]; defaultExit: string }
export type Traffic = { up: number; down: number; todayUp: number; todayDown: number }
export type Field = { key: string; label: string; kind: string; value?: string; options?: { value: string; label: string }[] }
export type Browser = { url: string; callback: boolean; finalUrl?: string; cookies?: string[]; earlyCookies?: string[] }
export type Challenge = { id: string; message?: string; error?: string; fields?: Field[]; browser?: Browser }
export type Status = 'off' | 'connecting' | 'auth' | 'connected' | 'error'
export type ExitLive = Traffic & { status: Status; error?: string; certError?: boolean; address?: string; latency?: number; since?: string; challenge?: Challenge }
export type Conn = { id: number; app: string; appPath: string; host: string; port: number; udp?: boolean; rule: string; exit: string; up: number; down: number; totalUp: number; totalDown: number; error?: string }
export type Live = { revision: number; running: boolean; error?: string; total: Traffic; exits: Record<string, ExitLive>; rules: Record<string, Traffic>; apps: Record<string, Traffic>; conns: Conn[] }
export type Info = { service: 'ok' | 'missing' | 'stopped' | 'old'; version: string }
export type FoundLink = { name: string; protocol: string; server: string; network: string; link: string }
export type VPNFile = { name: string; config: string; kind: Kind; server: string; needPassword: boolean; username?: string }
export type Certificate = { subject: string; issuer: string; expires: string; sha256: string; pin: string; valid: boolean }

export class ApiError extends Error {
  code: string
  constructor(code: string, message: string) {
    super(t.errors[code] ?? t.errors.unknown)
    this.code = code
    this.cause = message
  }
}

export async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  let response: Response
  try {
    response = await fetch(path, { method, body: body === undefined ? undefined : JSON.stringify(body) })
  } catch (error) {
    throw new ApiError('service', String(error))
  }
  const value = await response.json().catch(() => null)
  if (!response.ok) throw new ApiError(value?.code ?? 'service', value?.message ?? '')
  return value as T
}

/** What the app knows about a newer release. */
export type Update = { version?: string; step?: 'checking' | 'downloading' | 'restarting'; part: number; checked?: string; error?: { code: string; message: string } }

export function useUpdate() {
  const [status, setStatus] = useState<Update>()
  const busy = !!status?.step
  const refresh = () => call<Update>('GET', '/app/update').then(setStatus, () => {})
  useEffect(() => {
    refresh()
    const timer = setInterval(refresh, busy ? 500 : 60_000)
    return () => clearInterval(timer)
  }, [busy])
  return {
    ...status, busy,
    check: () => {
      setStatus({ ...status, step: 'checking', part: 0 })
      return call('POST', '/app/update/check').finally(refresh)
    },
    install: () => {
      setStatus({ ...status, step: 'downloading', part: 0, error: undefined })
      return call('POST', '/app/update/install').catch(refresh)
    },
  }
}

export const zero: Traffic = { up: 0, down: 0, todayUp: 0, todayDown: 0 }
export type History = { up: number; down: number }[]
const points = 60

export type Masir = {
  info?: Info; state?: State; live?: Live; lists: SiteList[]; listsVersion: string; history: History; trails: Record<string, number[]>
  refreshInfo: () => Promise<void>
  /** Sends a change. The service answers with the complete new state. */
  change: (method: string, path: string, body?: unknown) => Promise<State>
}

export function useMasir(): Masir {
  const [info, setInfo] = useState<Info>()
  const [state, setState] = useState<State>()
  const [lists, setLists] = useState<Lists>({ version: '', lists: [] })
  const [live, setLive] = useState<Live>()
  const [history, setHistory] = useState<History>(() => Array(points).fill({ up: 0, down: 0 }))
  const [trails, setTrails] = useState<Record<string, number[]>>({})
  const revision = useRef(-1)

  const refreshInfo = async () => setInfo(await call<Info>('GET', '/app/info'))

  useEffect(() => {
    let stopped = false
    let timer = 0
    const tick = async () => {
      if (!document.hidden) {
        try {
          const next = await call<Live>('GET', '/api/live')
          if (stopped) return
          if (next.revision !== revision.current) {
            const [answer, newest] = await Promise.all([call<{ state: State }>('GET', '/api/state'), call<Lists>('GET', '/api/lists')])
            if (stopped) return
            revision.current = next.revision
            setState(answer.state)
            setLists(newest)
          }
          setLive(next)
          setTrails((old) => Object.fromEntries(Object.entries(next.exits).map(([id, e]) => [id, [...(old[id] ?? Array(points).fill(0)).slice(1), e.up + e.down]])))
          setHistory((old) => [...old.slice(1), { up: next.total.up, down: next.total.down }])
          setInfo((old) => (old?.service === 'stopped' ? undefined : old))
        } catch {
          if (!stopped) await refreshInfo().catch(() => {})
        }
      }
      if (!stopped) timer = window.setTimeout(tick, 1000)
    }
    refreshInfo().catch(() => {}).finally(tick)
    return () => {
      stopped = true
      clearTimeout(timer)
    }
  }, [])

  useEffect(() => {
    if (!info) refreshInfo().catch(() => {})
  }, [info])

  return {
    info, state, live, lists: lists.lists, listsVersion: lists.version, history, trails, refreshInfo,
    change: async (method, path, body) => {
      const next = await call<State>(method, path, body)
      setState(next)
      return next
    },
  }
}

export type Known = { id: string; name: string; color: number; status: Status; traffic: Traffic; live?: ExitLive; exit?: Exit }

/** Every exit with its name and live numbers, the built-in ones too. */
export function knownExits(state: State, live?: Live): Known[] {
  const build = (id: string, name: string, color: number, exit?: Exit): Known => {
    const now = live?.exits[id]
    return { id, name, color, exit, live: now, status: now?.status ?? 'off', traffic: now ?? zero }
  }
  return [build('direct', t.direct, 1), ...state.exits.map((e) => build(e.id, e.name, e.color, e))]
}

export const blocked: Known = { id: 'block', name: t.block, color: 0, status: 'connected', traffic: zero }
export const ruleName = (rule: Rule) => rule.name || [...rule.apps.map((a) => a.name), ...rule.sites, ...(rule.lists?.length ? [t.readyLists] : [])].slice(0, 2).join(lang2(', '))
const lang2 = (comma: string) => (document.documentElement.lang === 'fa' ? '، ' : comma)

export type Category = 'net' | 'vpn' | 'v2ray'
export type ExitGroup = { id: string; category: Category; name: string; sub?: Subscription; exits: Known[] }
export const categoryOf = (exit: Known): Category => (!exit.exit || exit.exit.kind === 'direct' || exit.exit.kind === 'interface' ? 'net' : exit.exit.kind === 'v2ray' ? 'v2ray' : 'vpn')

/** The exits by type. Each subscription is a group of its own. */
export function exitGroups(state: State, exits: Known[]): ExitGroup[] {
  const of = (category: Category, name: string): ExitGroup => ({ id: category, category, name, exits: exits.filter((e) => categoryOf(e) === category && !e.exit?.sub) })
  return [
    of('net', t.groupNet), of('vpn', t.groupVpn),
    ...state.subs.map((sub): ExitGroup => ({ id: sub.id, category: 'v2ray', name: sub.name, sub, exits: exits.filter((e) => e.exit?.sub === sub.id) })),
    of('v2ray', t.groupV2ray),
  ].filter((g) => g.exits.length > 0 || g.sub)
}
