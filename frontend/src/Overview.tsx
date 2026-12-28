import { useMemo, useRef } from 'react'
import { blocked, knownExits, zero, type History, type Known, type Masir } from './api'
import { num, percent, sizeText, speed, speedText, t } from './i18n'
import { menuButton, useActions } from './Menu'
import { StartNote } from './Packs'
import { AppIcon, Dot, Empty, Icon, Switch, exitColor, exitStyle, statusText } from './ui'

function Stat({ icon, color, label, value }: { icon?: string; color?: string; label: string; value: [string, string] }) {
  return (
    <div className="stat-item">
      <span className="stat-label">{icon && <span className="stat-icon" style={{ color }}><Icon name={icon} small /></span>}{label}</span>
      <span className="stat-value num">{value[0]}<span className="stat-unit">{value[1]}</span></span>
    </div>
  )
}

function curve(values: number[], top: number): string {
  const step = 400 / (values.length - 1)
  const y = (v: number) => 86 - (v / top) * 74
  return values.map((v, i) => {
    if (i === 0) return `M0,${y(v).toFixed(1)}`
    const x = i * step
    return `C${(x - step / 2).toFixed(1)},${y(values[i - 1]).toFixed(1)} ${(x - step / 2).toFixed(1)},${y(v).toFixed(1)} ${x.toFixed(1)},${y(v).toFixed(1)}`
  }).join(' ')
}

function Chart({ history }: { history: History }) {
  const top = Math.max(12_500, ...history.map((p) => Math.max(p.up, p.down))) * 1.1
  const down = curve(history.map((p) => p.down), top)
  const up = curve(history.map((p) => p.up), top)
  return (
    <div className="chart">
      <span className="chart-top num">{speedText(top / 1.1)}</span>
      <svg viewBox="0 0 400 96" preserveAspectRatio="none" role="img" aria-label={t.liveSpeed}>
        <defs><linearGradient id="fill" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stopColor="var(--ink-primary)" stopOpacity="0.16" /><stop offset="100%" stopColor="var(--ink-primary)" stopOpacity="0" /></linearGradient></defs>
        {[12, 49, 86].map((y) => <line key={y} className="chart-guide" x1="0" y1={y} x2="400" y2={y} />)}
        <path d={`${down} L400,86 L0,86 Z`} fill="url(#fill)" />
        <path className="chart-line is-up" d={up} />
        <path className="chart-line" d={down} />
      </svg>
    </div>
  )
}

const ROWS = 4
const ROW = 62
type AppNode = { path: string; name: string; speed: number }
type Speed = { up: number; down: number }

/** How fast the light runs in a fibre. Few steps, because a new duration restarts the animation. */
const pace = (value: number) => (value > 250_000 ? 'is-fast' : value > 12_500 ? 'is-medium' : value > 125 ? 'is-slow' : '')

/**
 * Apps on one side, exits on the other, a glass fibre between them. Its width
 * is the speed. The light runs to the exit for uploads and to the app for downloads.
 */
function Flow({ masir, exits }: { masir: Masir; exits: Known[] }) {
  // An average of the last seconds, so that the ribbons breathe and do not jump.
  const smooth = useRef(new Map<string, Speed>())
  const actions = useActions()
  const { apps, shown, fibres, height } = useMemo(() => {
    const now = new Map<string, Speed>()
    const names = new Map<string, string>()
    for (const c of masir.live?.conns ?? []) {
      const key = `${c.appPath}\n${c.exit}`
      const old = now.get(key)
      now.set(key, { up: (old?.up ?? 0) + c.up, down: (old?.down ?? 0) + c.down })
      names.set(c.appPath, c.app)
    }
    for (const key of new Set([...now.keys(), ...smooth.current.keys()])) {
      const old = smooth.current.get(key), next = now.get(key)
      const value = { up: (old?.up ?? 0) * 0.6 + (next?.up ?? 0) * 0.4, down: (old?.down ?? 0) * 0.6 + (next?.down ?? 0) * 0.4 }
      if (value.up + value.down < 1 && !next) smooth.current.delete(key)
      else smooth.current.set(key, value)
    }
    const byApp = new Map<string, AppNode>()
    for (const [key, value] of smooth.current) {
      const path = key.split('\n')[0]
      const node = byApp.get(path) ?? { path, name: names.get(path) ?? path.split('/').pop()!.replace('.app', ''), speed: 0 }
      node.speed += value.up + value.down
      byApp.set(path, node)
    }
    // Traffic without a known app has no path. It belongs to the row of the other apps, which has none either.
    const unknown = byApp.get('')
    byApp.delete('')
    const sorted = [...byApp.values()].sort((a, b) => b.speed - a.speed)
    const apps = sorted.length + (unknown ? 1 : 0) > ROWS ? sorted.slice(0, ROWS - 1) : sorted.slice()
    const rest = [...sorted.slice(apps.length), ...(unknown ? [unknown] : [])]
    if (rest.length > 0) apps.push({ path: '', name: t.otherApps, speed: rest.reduce((s, a) => s + a.speed, 0) })
    const appRow = (path: string) => { const i = apps.findIndex((a) => a.path === path); return i < 0 ? apps.length - 1 : i }

    const used = new Set([...smooth.current.keys()].map((k) => k.split('\n')[1]))
    const shown = [...exits.filter((e) => used.has(e.id)), ...(used.has('block') ? [blocked] : []), ...exits.filter((e) => !used.has(e.id) && e.status !== 'off')].slice(0, Math.max(ROWS, used.size))

    const flows = new Map<string, Speed>()
    for (const [key, value] of smooth.current) {
      const [path, exit] = key.split('\n')
      const to = shown.findIndex((e) => e.id === exit)
      if (to < 0) continue
      const id = `${appRow(path)}-${to}`, old = flows.get(id)
      flows.set(id, { up: (old?.up ?? 0) + value.up, down: (old?.down ?? 0) + value.down })
    }
    const ordered = [...flows].sort(([a], [b]) => a.localeCompare(b, 'en', { numeric: true })) // fibres leave a row in the order of their ends, so they cross less
    const row = ROW
    const height = Math.max(apps.length, shown.length, 1) * row
    const both = (v: Speed) => v.up + v.down
    const top = Math.max(...[...flows.values()].map(both), 1)
    const plain = (value: Speed) => 3 + 11 * Math.sqrt(both(value) / top)
    const sums = new Map<string, number>()
    for (const [key, value] of flows) key.split('-').forEach((node, side) => sums.set(`${side}-${node}`, (sums.get(`${side}-${node}`) ?? 0) + plain(value)))
    const fit = Math.min(1, 30 / Math.max(...sums.values(), 1)) // all fibres of a row stay inside it
    const width = (value: Speed) => plain(value) * fit
    const offset = (nodes: number) => (height - nodes * row) / 2
    const place = (side: 'from' | 'to', index: number, id: string) => {
      const mine = ordered.filter(([k]) => Number(k.split('-')[side === 'from' ? 0 : 1]) === index)
      const sum = mine.reduce((s, [, v]) => s + width(v), 0)
      let y = offset(side === 'from' ? apps.length : shown.length) + index * row + row / 2 - sum / 2
      for (const [k, v] of mine) {
        if (k === id) return y
        y += width(v)
      }
      return y
    }
    const fibres = ordered.map(([id, value]) => {
      const [from, to] = id.split('-').map(Number)
      const w = width(value), a = place('from', from, id) + w / 2, b = place('to', to, id) + w / 2
      return { id, w, color: shown[to].color, light: pace(both(value)), incoming: value.down > value.up, path: `M340,${a} C205,${a} 135,${b} 0,${b}` }
    })
    return { apps, shown, fibres, height }
  }, [masir.live])

  const total = shown.reduce((s, e) => s + e.traffic.up + e.traffic.down, 0)
  if (apps.length === 0) return <p className="quiet hub-empty">{t.noTraffic}</p>
  const lit = new Set(fibres.filter((f) => f.light).map((f) => f.id.split('-')[1]))
  return (
    <div className="hub-map" style={{ height }}>
      <div className="hub-col">
        {apps.map((app) => (
          <button className="hub-node is-app" type="button" key={app.path || 'other'} {...menuButton((e) => actions.app(e, { path: app.path, app: app.name }))} aria-haspopup={app.path ? 'menu' : undefined}>
            <AppIcon path={app.path} name={app.name} />
            <div className="hub-info"><span className="hub-name cut" dir="auto">{app.name}</span><span className="hub-speed num">{speedText(app.speed)}</span></div>
          </button>
        ))}
      </div>
      <svg className="hub-fibres" viewBox={`0 0 340 ${height}`} preserveAspectRatio="none" aria-hidden="true">
        <defs>{shown.map((exit) => <linearGradient key={exit.id} id={`light-${exit.color}`} gradientUnits="userSpaceOnUse" x1="340" x2="0" y1="0" y2="0"><stop offset="0%" stopColor="var(--fibre)" /><stop offset="70%" stopColor={exitColor(exit.color)} /></linearGradient>)}</defs>
        {fibres.map((f) => (
          <g key={f.id}>
            <path className="fibre-glass" d={f.path} stroke={`url(#light-${f.color})`} strokeWidth={f.w} />
            {f.light && <g className={`fibre-light ${f.light}${f.incoming ? ' is-incoming' : ''}`} style={exitStyle(f.color)} strokeWidth={Math.min(3, f.w * 0.5)}><path className="light-tail" d={f.path} /><path className="light-head" d={f.path} /></g>}
          </g>
        ))}
      </svg>
      <div className="hub-col">
        {shown.map((exit, i) => {
          const now = exit.traffic.up + exit.traffic.down
          return (
            <button className={`hub-node is-exit${lit.has(String(i)) ? ' is-lit' : ''}`} type="button" key={exit.id} style={exitStyle(exit.color)} {...menuButton((e) => actions.exit(e, exit))}>
              <span className="hub-port" />
              <div className="hub-info">
                <span className="hub-name cut" dir="auto">{exit.name}</span>
                <span className="hub-speed num">{exit.status === 'connected' ? speedText(now) : statusText[exit.status]}</span>
              </div>
              {exit.status === 'connected' && total > 0 && now > 0 && <span className="hub-share num">{percent(now / total)}</span>}
            </button>
          )
        })}
      </div>
    </div>
  )
}

/** Today's usage: one bar with a part for each exit. */
function Usage({ exits, go }: { exits: Known[]; go: () => void }) {
  const actions = useActions()
  const used = (e: Known) => e.traffic.todayUp + e.traffic.todayDown
  const total = exits.reduce((sum, e) => sum + used(e), 0)
  const listed = exits.filter((e) => used(e) > 0).sort((a, b) => used(b) - used(a))
  return (
    <section className="card usage">
      <div className="card-head"><h2 className="card-title">{t.usedToday}</h2><span className="usage-total num">{sizeText(total)}</span></div>
      <div className="usage-bar" aria-hidden="true">{listed.map((e) => <span key={e.id} style={{ ...exitStyle(e.color), flexGrow: used(e) / total }} />)}</div>
      <div className="usage-list">
        {listed.slice(0, 4).map((e) => (
          <button className="usage-row" type="button" key={e.id} onClick={go} onContextMenu={(event) => actions.exit(event, e)}><Dot color={e.color} /><span className="cut" dir="auto">{e.name}</span><span className="usage-size num">{sizeText(used(e))}</span><span className="usage-share num">{percent(used(e) / total)}</span></button>
        ))}
      </div>
    </section>
  )
}

export function Overview({ masir, go, onToggle, busy }: { masir: Masir; go: (page: string) => void; onToggle: (on: boolean) => void; busy: boolean }) {
  const actions = useActions()
  const state = masir.state!
  const live = masir.live
  const exits = knownExits(state, live)
  const total = live?.total ?? zero
  const connected = exits.filter((e) => e.status === 'connected').length
  const active = state.rules.filter((r) => r.on).length
  return (
    <div className="page-body">
      {state.exits.length === 0 && (
        <Empty image="/welcome.png" title={t.emptyExits} text={t.emptyExitsText}>
          <button className="btn btn-primary" type="button" onClick={() => actions.editExit()}><Icon name="plus" small />{t.addExit}</button>
        </Empty>
      )}
      {state.exits.length > 0 && state.rules.length === 0 && <StartNote onOpen={actions.addPacks} />}
      <section className="card hub">
        <div className="hub-head">
          <Switch large on={state.on} disabled={busy} label={t.toggle} onChange={onToggle} />
          <div className="hub-state">
            <h2>{busy ? t.starting : state.on ? t.isOn : t.isOff}</h2>
            {state.on && <p className="num">{t.summary(num(connected), num(active))}</p>}
          </div>
          {state.on && <div className="hub-stats">
            <Stat icon="down" color="var(--ink-primary)" label={t.down} value={speed(total.down)} />
            <Stat icon="up" color="var(--ink-muted)" label={t.up} value={speed(total.up)} />
          </div>}
        </div>
        {state.on && state.exits.length > 0 && <Flow masir={masir} exits={exits} />}
      </section>
      <div className="overview-foot">
        <section className="card">
          <div className="card-head">
            <h2 className="card-title">{t.liveSpeed}</h2>
            <div className="chart-legend">
              <span className="legend-item"><span className="legend-line" style={{ background: 'var(--ink-primary)' }} />{t.down}</span>
              <span className="legend-item"><span className="legend-line" style={{ background: 'var(--ink-muted)' }} />{t.up}</span>
            </div>
          </div>
          <Chart history={masir.history} />
        </section>
        <Usage exits={exits} go={() => go('exits')} />
      </div>
    </div>
  )
}
