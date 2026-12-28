import { useState } from 'react'
import { blocked, knownExits, ruleName, type Conn, type Live, type Masir } from './api'
import { liveError, num, sizeText, speedText, t } from './i18n'
import { menuButton, useActions, type Filter } from './Menu'
import { AppIcon, Dot, Icon, Pill } from './ui'

const ROWS = 30
const seen = (c: Conn) => ({ host: c.host, path: c.appPath, app: c.app, rule: c.rule, exit: c.exit })

/** Joins connections of one app to the same site, so that the list stays short. */
function merge(list: Conn[]): (Conn & { count: number })[] {
  const rows = new Map<string, Conn & { count: number }>()
  for (const c of list) {
    const key = `${c.host} ${c.rule} ${c.exit}`
    const row = rows.get(key)
    if (!row) { rows.set(key, { ...c, count: 1 }); continue }
    row.count++
    row.up += c.up
    row.down += c.down
    row.totalUp += c.totalUp
    row.totalDown += c.totalDown
    if (!c.error) row.error = undefined
  }
  return [...rows.values()].sort((a, b) => b.totalUp + b.totalDown - a.totalUp - a.totalDown)
}

export function TrafficPage({ masir, paused, filter }: { masir: Masir; paused?: Live; filter: Filter }) {
  const actions = useActions()
  const [query, setQuery] = useState(filter.query ?? '')
  const [only, setOnly] = useState(filter.only)
  const [open, setOpen] = useState<Record<string, boolean>>({})
  const state = masir.state!
  const live = paused ?? masir.live
  const exits = knownExits(state, live)
  const exitOf = (id: string) => (id === 'block' ? blocked : exits.find((e) => e.id === id) ?? blocked)
  const q = query.trim().toLowerCase()
  const conns = (live?.conns ?? []).filter((c) => (!only || c.exit === only) && (!q || c.host.toLowerCase().includes(q) || c.app.toLowerCase().includes(q)))
  const groups = new Map<string, Conn[]>()
  for (const c of conns) groups.set(c.appPath, [...(groups.get(c.appPath) ?? []), c])
  const sum = (list: Conn[], pick: (c: Conn) => number) => list.reduce((s, c) => s + pick(c), 0)
  // Total first: an order by speed alone would shuffle the list every second.
  const sorted = [...groups].sort((a, b) => sum(b[1], (c) => c.totalUp + c.totalDown) - sum(a[1], (c) => c.totalUp + c.totalDown))
  const rule = (c: Conn) => {
    if (c.rule === 'internal') return t.internal
    const found = state.rules.find((r) => r.id === c.rule)
    return found ? ruleName(found) : t.everythingElse
  }
  const used = new Set(live?.conns.map((c) => c.exit))
  return (
    <div className="page-body">
      <div className="traffic-toolbar">
        <div className="input-with-icon traffic-search"><Icon name="search" small /><input className="input" placeholder={t.search} aria-label={t.search} value={query} onChange={(e) => setQuery(e.target.value)} /></div>
        <div className="traffic-filters" role="group" aria-label={t.exit}>
          <button className={`chip-filter${only ? '' : ' is-active'}`} type="button" aria-pressed={!only} onClick={() => setOnly(undefined)}>{t.all}</button>
          {[...exits, blocked].filter((e) => used.has(e.id) || e.id === only).map((e) => <button key={e.id} className={`chip-filter${only === e.id ? ' is-active' : ''}`} type="button" aria-pressed={only === e.id} onClick={() => setOnly(e.id)}><Dot color={e.color} />{e.name}</button>)}
        </div>
      </div>
      {sorted.map(([path, list], i) => {
        const expanded = open[path] ?? i < 2
        const name = list[0].app || t.unknownApp
        return (
          <section className="traffic-group" key={path || '?'}>
            <div className="traffic-group-bar" onContextMenu={path ? (e) => actions.app(e, { path, app: name }) : undefined}>
            <button className="traffic-group-head" type="button" aria-expanded={expanded} onClick={() => setOpen({ ...open, [path]: !expanded })}>
              <span className="traffic-group-title"><Icon name={expanded ? 'chevDown' : 'chevSide'} small /><AppIcon path={path} name={path} /><span className="cut" dir="auto">{name}</span><span className="traffic-count num">{t.connections(num(list.length))}</span></span>
              <span className="traffic-group-stats num"><span>{t.speed} <strong>{speedText(sum(list, (c) => c.up + c.down))}</strong></span><span>{t.total} <strong>{sizeText(sum(list, (c) => c.totalUp + c.totalDown))}</strong></span></span>
            </button>
            {path && <button className="btn btn-icon" type="button" aria-label={t.actionsOf(name)} {...menuButton((e) => actions.app(e, { path, app: name }))}><Icon name="more" small /></button>}
            </div>
            {expanded && (
              <table className="traffic-table">
                <colgroup><col style={{ width: '26%' }} /><col style={{ width: '18%' }} /><col style={{ width: '28%' }} /><col style={{ width: '14%' }} /><col style={{ width: '14%' }} /></colgroup>
                <thead><tr><th>{t.site}</th><th>{t.rule}</th><th>{t.exit}</th><th className="col-num">{t.speed}</th><th className="col-num">{t.total}</th></tr></thead>
                <tbody>
                  {merge(list).slice(0, ROWS).map((c) => (
                    <tr key={`${c.host} ${c.rule} ${c.exit}`} onContextMenu={(e) => actions.site(e, seen(c))}>
                      <td><span className="traffic-site"><span className="traffic-domain cut" title={`${c.host}:${c.port}`}>{c.host}</span><button className="btn btn-icon" type="button" aria-label={t.actionsOf(c.host)} {...menuButton((e) => { e.stopPropagation(); actions.site(e, seen(c)) })}><Icon name="more" small /></button></span></td>
                      <td className="cut" dir="auto">{rule(c)}</td>
                      <td><Pill exit={exitOf(c.exit)} /></td>
                      {c.error && c.exit !== 'block' ? <td colSpan={2} className="col-num is-err" title={c.error}>{liveError(c.error)}</td> : <><td className="col-num num">{speedText(c.up + c.down)}</td><td className="col-num num">{sizeText(c.totalUp + c.totalDown)}</td></>}
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </section>
        )
      })}
      {sorted.length === 0 && <p className="quiet center">{!state.on ? t.trafficOff : q || only ? t.noMatch : t.noTraffic}</p>}
    </div>
  )
}
