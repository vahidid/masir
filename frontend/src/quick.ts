// Changes to the rules from a right click. The first rule that fits wins, so
// each change must also put its rule above the one that catches the traffic now.
import type { AppRef, Rule, State } from './api'

export type Target = { app: AppRef } | { site: string }
/** The traffic that the user pointed at. A whole app has no host. `covers` gives the sites in the lists of a rule. */
export type Seen = { host?: string; path: string; app: string; rule?: string; exit?: string; covers?: (rule: Rule) => string[] }

const bundle = (path: string) => /[^/]+\.app$/.exec(path)?.[0]
// macOS keeps its own apps, such as Safari, under a second path.
const sameApp = (path: string, app: string) => path === app || path.startsWith(app + '/') || (!!bundle(app) && bundle(app) === bundle(path))
const inSite = (host: string, site: string) => host === site || host.endsWith('.' + site)

export function catches(rule: Rule, seen: Seen): boolean {
  if (!rule.on) return false
  // The service says which rule it used. It also knows address ranges, which this check does not.
  if (seen.host && seen.rule === rule.id) return true
  const app = rule.apps.some((a) => sameApp(seen.path, a.path))
  const site = !!seen.host && [...rule.sites, ...(seen.covers?.(rule) ?? [])].some((s) => inSite(seen.host!, s))
  return rule.both && rule.apps.length > 0 && rule.sites.length + (rule.lists?.length ?? 0) > 0 ? app && site : app || site
}

export const has = (rule: Rule, target: Target) => ('app' in target ? rule.apps.some((a) => sameApp(target.app.path, a.path)) : rule.sites.includes(target.site))
const size = (rule: Rule) => rule.apps.length + rule.sites.length + (rule.lists?.length ?? 0)
const plus = (rule: Rule, target: Target): Rule => (has(rule, target) ? rule : 'app' in target ? { ...rule, apps: [...rule.apps, target.app] } : { ...rule, sites: [...rule.sites, target.site] })
const minus = (rule: Rule, target: Target): Rule => ('app' in target ? { ...rule, apps: rule.apps.filter((a) => !sameApp(target.app.path, a.path)) } : { ...rule, sites: rule.sites.filter((s) => s !== target.site) })

/** Puts a new or changed rule in the list, high enough to catch the traffic. */
export function place(rules: Rule[], rule: Rule, seen: Seen): Rule[] {
  const rest = rules.filter((r) => r.id !== rule.id)
  const old = rules.findIndex((r) => r.id === rule.id)
  const own = old < 0 ? rest.length : old
  const first = catches(rule, { ...seen, rule: undefined }) ? rest.findIndex((r) => catches(r, seen)) : -1
  rest.splice(first < 0 ? own : Math.min(own, first), 0, rule)
  return rest
}

/** Sends the app or site through an exit. Its own rule changes, if it has one. */
export function send(rules: Rule[], target: Target, exit: string, seen: Seen): Rule[] {
  const own = rules.find((r) => size(r) === 1 && has(r, target))
  return place(rules, { ...(own ?? plus({ id: '', on: true, apps: [], sites: [], exit }, target)), on: true, exit }, seen)
}

/** Moves the app or site to a rule: a higher rule that names it too would win, so it leaves that one. */
export function join(rules: Rule[], id: string, target: Target, seen: Seen): Rule[] {
  const at = rules.findIndex((r) => r.id === id)
  const freed = rules.map((r, i) => (i < at && r.on && !r.both && size(r) > 1 && has(r, target) ? minus(r, target) : r))
  return place(freed, plus(rules[at], target), { ...seen, rule: freed.some((r, i) => r !== rules[i] && r.id === seen.rule) ? undefined : seen.rule })
}

type Send = (method: string, path: string, body?: unknown) => Promise<State>

/** Makes the service's rules equal to `next`. A rule that it does not know gets a new id. */
export async function store(change: Send, old: Rule[], next: Rule[]): Promise<void> {
  const order: string[] = []
  let now = old.map((r) => r.id)
  for (const rule of old) {
    if (!next.some((r) => r.id === rule.id)) now = (await change('DELETE', `/api/rules/${rule.id}`)).rules.map((r) => r.id)
  }
  for (const rule of next) {
    const before = old.find((r) => r.id === rule.id)
    if (before && JSON.stringify(before) === JSON.stringify(rule)) { order.push(rule.id); continue }
    const { rules } = await (before ? change('PUT', `/api/rules/${rule.id}`, rule) : change('POST', '/api/rules', rule))
    order.push(before ? rule.id : rules[rules.length - 1].id)
    now = rules.map((r) => r.id)
  }
  if (order.join() !== now.join()) await change('PUT', '/api/rules', order)
}
