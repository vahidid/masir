import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { blocked, type Known, type Masir } from './api'
import { Picture, type Line } from './canvas'
import { exitsToShow, maxApps, smoothen, streamsOf, type Speed } from './flow'
import { num, speedText, t } from './i18n'
import { menuButton, useActions } from './Menu'
import { AppIcon, Icon, exitStyle, statusText } from './ui'

export type Mode = 'off' | 'starting' | 'on'
const ROW = 54
const BUNDLE = 40 // all streams together in the junction

type Hover = { app?: number; exit?: string }

/** Apps, the junction with the main switch, and exits. While Masir starts it shows each exit come up. */
export function Stage({ masir, exits, mode, ready, total, busy, onToggle, go }: {
  masir: Masir; exits: Known[]; mode: Mode; ready: number; total: number; busy: boolean; onToggle: (on: boolean) => void; go: () => void
}) {
  const actions = useActions()
  const canvas = useRef<HTMLCanvasElement>(null)
  const picture = useRef<Picture>(null)
  const speeds = useRef(new Map<string, Speed>())
  const order = useRef<string[]>([])
  const [hover, setHover] = useState<Hover>({})
  const { live } = masir
  const running = mode !== 'off' && !!live?.running

  const { apps, streams, shown, more } = useMemo(() => {
    speeds.current = mode === 'on' ? smoothen(speeds.current, live?.conns ?? []) : new Map()
    const found = streamsOf(speeds.current, new Map(live?.conns.map((c) => [c.appPath, c.app])), t.otherApps, order.current)
    order.current = found.apps.map((a) => a.path)
    const used = new Set(found.streams.map((s) => s.exit))
    return { ...found, ...exitsToShow([...exits, blocked], used) }
  }, [live, mode, masir.state])

  const status = (exit: Known) => (mode === 'off' ? 'off' : mode === 'starting' && (!running || exit.status === 'off') ? 'connecting' : exit.status)
  const rows = Math.max(shown.length + (more ? 1 : 0), apps.length, 4)
  const height = rows * ROW
  const exitY = (i: number) => (height - (shown.length + (more ? 1 : 0)) * ROW) / 2 + (i + 0.5) * ROW
  const appY = (i: number) => (height - Math.max(apps.length, 1) * ROW) / 2 + (i + 0.5) * ROW

  useLayoutEffect(() => {
    const element = canvas.current!
    picture.current = new Picture(element, () => document.documentElement.dir === 'rtl')
    const size = new ResizeObserver(([entry]) => picture.current!.resize(entry.contentRect.width, entry.contentRect.height))
    size.observe(element)
    return () => { size.disconnect(); picture.current!.stop() }
  }, [])

  useEffect(() => {
    const css = getComputedStyle(document.documentElement), color = (name: string) => css.getPropertyValue(name).trim()
    const paint = (exit: Known) => color(exit.color ? `--exit-${exit.color}` : '--status-off')
    const at = (id: string) => shown.findIndex((e) => e.id === id)
    const visible = streams.filter((s) => at(s.exit) >= 0 && status(shown[at(s.exit)]) === 'connected').sort((a, b) => at(a.exit) - at(b.exit) || a.app - b.app)
    const top = Math.max(...visible.map((s) => s.up + s.down), 1)
    const plain = visible.map((s) => 1.5 + 12 * Math.sqrt((s.up + s.down) / top) * Math.min(1, Math.log10(1 + s.up + s.down) / 5))
    const sum = plain.reduce((a, b) => a + b, 0), fit = Math.min(1, BUNDLE / Math.max(sum, 1))
    const dimmed = (app: number | undefined, exit?: string) => (hover.app !== undefined && hover.app !== app) || (hover.exit !== undefined && hover.exit !== exit)
    // Streams that share a row lie side by side in it.
    const spread = (index: number, same: (i: number) => boolean) => {
      const mine = visible.map((_, i) => i).filter(same), all = mine.reduce((a, i) => a + plain[i] * fit, 0)
      return mine.filter((i) => i < index).reduce((a, i) => a + plain[i] * fit, 0) + (plain[index] * fit) / 2 - all / 2
    }
    const lines: Line[] = shown.filter((e) => !visible.some((s) => s.exit === e.id)).map((exit, i) => {
      const now = status(exit)
      return {
        id: `exit ${exit.id}`, to: exitY(at(exit.id)), mid: 0, color: paint(exit), kind: now === 'connected' ? 'ready' : now === 'connecting' ? 'wait' : 'rest',
        width: 1.5, up: 0, down: 0, dim: dimmed(undefined, exit.id), delay: mode === 'starting' ? i * 110 : 0,
      }
    })
    if (apps.length === 0) lines.push({ id: 'mac', from: appY(0), mid: 0, color: color('--ink-secondary'), kind: running ? 'ready' : 'rest', width: 1.5, up: 0, down: 0, dim: false, delay: 0 })
    let edge = (-sum * fit) / 2
    visible.forEach((s, i) => {
      const width = plain[i] * fit
      lines.push({
        id: `${apps[s.app].path} ${s.exit}`, from: appY(s.app) + spread(i, (j) => visible[j].app === s.app), to: exitY(at(s.exit)) + spread(i, (j) => visible[j].exit === s.exit),
        mid: edge + width / 2, color: paint(shown[at(s.exit)]), kind: 'stream', width, up: s.up, down: s.down, dim: dimmed(s.app, s.exit), delay: s.app * 70,
      })
      edge += width
    })
    picture.current!.show(lines, { quiet: color('--fibre'), head: '#F4FAFF', dark: document.documentElement.dataset.theme === 'dark' })
  }, [live, mode, masir.state, hover])

  const lit = (app: number, exit: string) => streams.some((s) => s.app === app && s.exit === exit)
  const faded = (side: Hover) => (hover.app !== undefined && (side.exit !== undefined ? !lit(hover.app, side.exit) : side.app !== hover.app))
    || (hover.exit !== undefined && (side.app !== undefined ? !lit(side.app, hover.exit) : side.exit !== hover.exit))
  const watch = (side: Hover) => ({ onMouseEnter: () => setHover(side), onMouseLeave: () => setHover({}), onFocus: () => setHover(side), onBlur: () => setHover({}) })
  const on = mode !== 'off'
  return (
    <div className={`stage is-${mode}`} style={{ height }}>
      <div className="stage-side">
        {apps.length === 0 && (
          <div className="stage-node">
            <span className="stage-mac"><Icon name="mac" /></span>
            <span className="stage-info"><span className="stage-name">{t.thisMac}</span>{mode === 'on' && <span className="stage-note">{t.noTraffic}</span>}</span>
          </div>
        )}
        {apps.map((app, i) => (
          <button className={`stage-node is-app${faded({ app: i }) ? ' is-faded' : ''}`} type="button" key={app.path || 'other'} style={{ animationDelay: `${Math.min(i, maxApps) * 60}ms` }} {...watch({ app: i })} {...menuButton((e) => actions.app(e, { path: app.path, app: app.name }))} aria-haspopup={app.path ? 'menu' : undefined}>
            <AppIcon path={app.path} name={app.name} small={false} />
            <span className="stage-info"><span className="stage-name cut" dir="auto">{app.name}</span><span className="stage-note num">{speedText(app.speed)}</span></span>
          </button>
        ))}
      </div>
      <div className="stage-field">
        <canvas ref={canvas} aria-hidden="true" />
        <button className="junction" type="button" role="switch" aria-checked={on} aria-label={t.toggle} aria-busy={mode === 'starting'} disabled={busy} onClick={() => onToggle(!on)}>
          {mode === 'starting' && total > 0 && (
            <svg className="junction-ring" viewBox="0 0 88 88" aria-hidden="true"><circle cx="44" cy="44" r="42" pathLength="100" strokeDasharray={`${(ready / total) * 100} 100`} opacity={ready ? 1 : 0} /></svg>
          )}
          <Icon name="power" />
        </button>
      </div>
      <div className="stage-side">
        {shown.map((exit) => {
          const now = status(exit)
          return (
            <button className={`stage-node is-exit is-${now}${faded({ exit: exit.id }) ? ' is-faded' : ''}`} type="button" key={exit.id} style={exitStyle(exit.color)} {...watch({ exit: exit.id })} {...menuButton((e) => actions.exit(e, exit))}>
              <span className="stage-port" />
              <span className="stage-info">
                <span className="stage-name cut" dir="auto">{exit.name}</span>
                {on && <span className="stage-note num">{now === 'connected' && mode === 'on' ? speedText(exit.id === 'block' ? 0 : exit.traffic.up + exit.traffic.down) : statusText[now]}</span>}
              </span>
            </button>
          )
        })}
        {more > 0 && <button className="stage-node stage-more" type="button" onClick={go}>{t.moreExits(num(more))}</button>}
      </div>
    </div>
  )
}
