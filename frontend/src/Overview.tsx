import { knownExits, zero, type History, type Known, type Masir } from './api'
import { num, percent, sizeText, speed, speedText, t } from './i18n'
import { useActions } from './Menu'
import { StartNote } from './Packs'
import { Stage } from './Stage'
import { progress } from './flow'
import { Dot, Empty, Icon, exitStyle } from './ui'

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

export function Overview({ masir, go, onToggle, turning, starting }: { masir: Masir; go: (page: string) => void; onToggle: (on: boolean) => void; turning?: 'on' | 'off'; starting: boolean }) {
  const actions = useActions()
  const state = masir.state!
  const live = masir.live
  const exits = knownExits(state, live)
  const total = live?.total ?? zero
  const connected = exits.filter((e) => e.status === 'connected').length
  const wanted = state.exits.filter((e) => e.on).map((e) => e.id)
  const { ready } = progress(wanted, live)
  const mode = starting ? 'starting' : state.on ? 'on' : 'off'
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
          <div className="hub-state">
            <h2>{turning === 'off' ? t.stopping : starting ? t.starting : state.on ? t.isOn : t.isOff}</h2>
            <p className="num" aria-live="polite">{starting ? wanted.length > 0 && t.readyCount(num(ready), num(wanted.length)) : state.on && t.summary(num(connected), num(active))}</p>
          </div>
          {mode === 'on' && <div className="hub-stats">
            <Stat icon="down" color="var(--ink-primary)" label={t.down} value={speed(total.down)} />
            <Stat icon="up" color="var(--ink-muted)" label={t.up} value={speed(total.up)} />
          </div>}
        </div>
        <Stage masir={masir} exits={exits} mode={mode} ready={ready} total={wanted.length} busy={!!turning} onToggle={onToggle} go={() => go('exits')} />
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
