import type { Conn, Known, Live } from './api'

export type Speed = { up: number; down: number }
export type AppNode = { path: string; name: string; speed: number }
export type Stream = Speed & { app: number; exit: string }

/** What is on the picture: at most this many apps and exits. */
export const maxApps = 5
export const maxExits = 6

const both = (v: Speed) => v.up + v.down

/** An average of the last seconds for each app and exit, so that the streams breathe and do not jump. */
export function smoothen(old: Map<string, Speed>, conns: Conn[]): Map<string, Speed> {
  const now = new Map<string, Speed>()
  for (const c of conns) {
    const key = `${c.appPath}\n${c.exit}`, sum = now.get(key)
    now.set(key, { up: (sum?.up ?? 0) + c.up, down: (sum?.down ?? 0) + c.down })
  }
  const next = new Map<string, Speed>()
  for (const key of new Set([...old.keys(), ...now.keys()])) {
    const a = old.get(key), b = now.get(key)
    const value = { up: (a?.up ?? 0) * 0.6 + (b?.up ?? 0) * 0.4, down: (a?.down ?? 0) * 0.6 + (b?.down ?? 0) * 0.4 }
    if (b || both(value) >= 1) next.set(key, value)
  }
  return next
}

/**
 * The apps with the most traffic, and the streams from each of them. The last
 * app stands for all others. An app of the last picture keeps its place.
 */
export function streamsOf(speeds: Map<string, Speed>, names: Map<string, string>, others: string, last: string[] = []): { apps: AppNode[]; streams: Stream[] } {
  const byApp = new Map<string, AppNode>()
  for (const [key, value] of speeds) {
    const path = key.split('\n')[0]
    const node = byApp.get(path) ?? { path, name: names.get(path) ?? path.split('/').pop()!.replace('.app', ''), speed: 0 }
    node.speed += both(value)
    byApp.set(path, node)
  }
  // Traffic without a known app has no path. It belongs to the other apps, which have none either.
  const unknown = byApp.get('')
  byApp.delete('')
  const sorted = [...byApp.values()].sort((a, b) => b.speed - a.speed)
  const apps = sorted.length + (unknown ? 1 : 0) > maxApps ? sorted.slice(0, maxApps - 1) : sorted.slice()
  const rest = [...sorted.slice(apps.length), ...(unknown ? [unknown] : [])]
  const place = (app: AppNode) => { const at = last.indexOf(app.path); return at < 0 ? last.length : at }
  apps.sort((a, b) => place(a) - place(b))
  if (rest.length > 0) apps.push({ path: '', name: others, speed: rest.reduce((sum, a) => sum + a.speed, 0) })
  const streams = new Map<string, Stream>()
  for (const [key, value] of speeds) {
    const [path, exit] = key.split('\n')
    const found = apps.findIndex((a) => a.path === path), app = found < 0 ? apps.length - 1 : found
    const id = `${app}\n${exit}`, old = streams.get(id)
    streams.set(id, { app, exit, up: (old?.up ?? 0) + value.up, down: (old?.down ?? 0) + value.down })
  }
  return { apps, streams: [...streams.values()] }
}

/** The exits to show, in their own order so that rows do not change places. Without room, those with traffic or a fault stay. */
export function exitsToShow(exits: Known[], used: Set<string>): { shown: Known[]; more: number } {
  const all = exits.filter((e) => e.id === 'direct' || e.exit?.on || used.has(e.id))
  if (all.length <= maxExits) return { shown: all, more: 0 }
  const rank = (e: Known) => (used.has(e.id) ? 0 : e.status === 'error' || e.status === 'auth' ? 1 : 2)
  const kept = new Set([...all].sort((a, b) => rank(a) - rank(b)).slice(0, maxExits - 1))
  return { shown: all.filter((e) => kept.has(e)), more: all.length - kept.size }
}

/** How many of the exits that are on have connected, and whether one is still on its way. */
export function progress(on: string[], live?: Live): { ready: number; waiting: boolean } {
  const status = (id: string) => (live?.running ? live.exits[id]?.status : undefined)
  return {
    ready: on.filter((id) => status(id) === 'connected').length,
    waiting: !live?.running || on.some((id) => status(id) === 'connecting' || status(id) === 'off'),
  }
}
