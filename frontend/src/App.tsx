import { useEffect, useRef, useState } from 'react'
import { useActionLayer } from './actions'
import { call, knownExits, useMasir, useUpdate, zero, type ApiError, type Info, type Live, type Masir } from './api'
import { progress } from './flow'
import { num, speedText, t } from './i18n'
import { Exits } from './Exits'
import { ActionsContext, type Filter } from './Menu'
import { Overview } from './Overview'
import { Rules } from './Rules'
import { SettingsPage } from './SettingsPage'
import { SignIn } from './SignIn'
import { TrafficPage } from './TrafficPage'
import { Dot, ErrorText, Icon, Switch, statusText } from './ui'

const pages = ['overview', 'exits', 'rules', 'traffic'] as const
type Page = (typeof pages)[number] | 'settings'

function Welcome({ masir }: { masir: Masir }) {
  // The service is down for a few seconds while it is replaced. That is not a fault, so the text stays.
  const [installing, setInstalling] = useState<Info['service']>()
  const [error, setError] = useState<ApiError>()
  const kind = installing ?? masir.info!.service
  const [title, text, button] = kind === 'missing' ? [t.welcome, t.welcomeText, t.install] : kind === 'old' ? [t.updateService, t.updateText, t.updateService] : [t.stopped, t.stoppedText, t.reinstall]
  const install = async () => {
    setInstalling(kind)
    setError(undefined)
    const failed = await call('POST', '/app/service/install').then(() => undefined, (e: ApiError) => e)
    await masir.refreshInfo().catch(() => {})
    if (failed?.code !== 'cancelled') setError(failed)
    setInstalling(undefined)
  }
  return (
    <main className="firstrun-shell">
      <div className="firstrun-card">
        <img className="firstrun-image" src={kind === 'missing' ? '/welcome.png' : '/icon.png'} alt="" data-small={kind !== 'missing'} />
        <h1 className="firstrun-title">{title}</h1>
        <p className="firstrun-desc">{text}</p>
        <div className="firstrun-actions"><button className="btn btn-primary btn-lg" type="button" disabled={!!installing} onClick={install}>{installing ? t.installing : button}</button></div>
        <ErrorText error={error} />
      </div>
    </main>
  )
}

function useToggle(masir: Masir) {
  const [turning, setTurning] = useState<'on' | 'off'>()
  const [error, setError] = useState<ApiError>()
  const toggle = async (on: boolean) => {
    setTurning(on ? 'on' : 'off')
    setError(undefined)
    try { await masir.change('PATCH', '/api/state', { on }) } catch (e) { setError(e as ApiError) }
    setTurning(undefined)
  }
  return { turning, error, toggle }
}

const startLimit = 15_000

/**
 * True from the switch-on until every exit has connected or failed. A server
 * that never answers must not hide the traffic, so there is a limit.
 */
function useStarting({ state, live }: Masir, turningOn: boolean): boolean {
  const [since, setSince] = useState(0)
  const on = state?.on
  const before = useRef(on)
  const waiting = turningOn || (!live?.error && progress(state?.exits.filter((e) => e.on).map((e) => e.id) ?? [], live).waiting)
  useEffect(() => {
    if (turningOn || (before.current === false && on)) setSince((old) => old || Date.now())
    else if (!on) setSince(0)
    before.current = on
  }, [turningOn, on])
  useEffect(() => {
    if (!since) return
    const timer = setTimeout(() => setSince(0), waiting ? Math.max(0, since + startLimit - Date.now()) : 1100) // time to see the last one light up
    return () => clearTimeout(timer)
  }, [since, waiting])
  return since > 0
}

export function App() {
  const masir = useMasir()
  const update = useUpdate()
  const [page, setPage] = useState<Page>('overview')
  const [filter, setFilter] = useState<Filter>({})
  const [paused, setPaused] = useState<Live>()
  const [asking, setAsking] = useState<string>()
  const asked = useRef(new Set<string>())
  const power = useToggle(masir)
  const starting = useStarting(masir, power.turning === 'on')
  const go = (next: string, show: Filter = {}) => { setPage(next as Page); setFilter(show) }
  const { actions, layer } = useActionLayer(masir, page, (show) => go('traffic', show), setAsking)

  // Show each new question of a VPN server once. After that the exit card has a button.
  useEffect(() => {
    for (const [id, exit] of Object.entries(masir.live?.exits ?? {})) {
      if (exit.challenge && !asked.current.has(exit.challenge.id)) {
        asked.current.add(exit.challenge.id)
        setAsking((old) => old ?? id)
      }
    }
  }, [masir.live])

  if (masir.info && masir.info.service !== 'ok') return <div className="app-window"><div className="drag-strip" /><Welcome masir={masir} /></div>
  if (!masir.state) return <div className="app-window"><div className="drag-strip" /><main className="firstrun-shell"><span className="spinner" aria-label={t.loading} /></main></div>

  const exits = knownExits(masir.state, masir.live)
  const needsAttention = exits.some((e) => e.status === 'auth' || e.status === 'error')
  const total = masir.live?.total ?? zero
  const asker = exits.find((e) => e.id === asking)
  const challenge = asker?.live?.challenge
  const nav = (id: Page) => (
    <button key={id} className={`nav-item${page === id ? ' is-active' : ''}`} type="button" aria-current={page === id ? 'page' : undefined} onClick={() => go(id)}>
      <Icon name={id} /><span>{t[id]}</span>{id === 'exits' && needsAttention && <span className="nav-dot" title={t.statusAuth} />}
    </button>
  )
  return (
    <ActionsContext value={actions}>
    <div className="app-window">
      <aside className="sidebar">
        <div className="sidebar-brand"><img className="brand-image" src="/icon.png" alt="" /><span className="brand-name">{t.app}</span></div>
        <nav className="sidebar-nav" aria-label={t.app}>{pages.map(nav)}</nav>
        <div className="sidebar-footer">
          {update.version && <button className="nav-item nav-update" type="button" onClick={() => go('settings')}><Icon name="down" /><span>{t.aNewVersion}</span></button>}
          {nav('settings')}
          <div className={`sidebar-status${masir.state.on ? '' : ' is-off'}`}><span className="sidebar-status-dot">{masir.state.on ? t.on : t.off}</span>{masir.state.on && <span className="num">{speedText(total.down)}</span>}</div>
        </div>
      </aside>
      <main className="main-pane">
        <header className="page-header">
          <h1 className="page-title">{t[page]}</h1>
          <div className="page-actions">
            {page === 'exits' && <button className="btn btn-primary" type="button" onClick={() => actions.editExit()}><Icon name="plus" small /><span>{t.addExit}</span></button>}
            {page === 'rules' && <button className="btn btn-primary" type="button" onClick={() => actions.editRule()}><Icon name="plus" small /><span>{t.addRule}</span></button>}
            {page === 'traffic' && masir.state.on && <button className="btn btn-secondary btn-sm" type="button" aria-pressed={!!paused} onClick={() => setPaused(paused ? undefined : masir.live)}><Icon name={paused ? 'play' : 'pause'} small /><span>{paused ? t.resume : t.pause}</span></button>}
          </div>
        </header>
        {(power.error || masir.live?.error) && <div className="banner"><ErrorText error={power.error ?? Object.assign(new Error(t.errors.engine), { cause: masir.live?.error })} /></div>}
        {page === 'overview' && <Overview masir={masir} go={go} turning={power.turning} starting={starting} onToggle={power.toggle} />}
        {page === 'exits' && <Exits masir={masir} onSignIn={setAsking} />}
        {page === 'rules' && <Rules masir={masir} />}
        {page === 'traffic' && <TrafficPage masir={masir} paused={paused} filter={filter} />}
        {page === 'settings' && <SettingsPage masir={masir} update={update} />}
      </main>
      {asker && challenge && <SignIn key={challenge.id} exit={asker} challenge={challenge} onClose={() => setAsking(undefined)} />}
      {layer}
    </div>
    </ActionsContext>
  )
}

/** The small window under the menu bar icon. */
export function Tray() {
  const masir = useMasir()
  const power = useToggle(masir)
  const show = () => call('POST', '/app/show').catch(() => {})
  const total = masir.live?.total ?? zero
  const exits = masir.state ? knownExits(masir.state, masir.live) : []
  const connected = exits.filter((e) => e.status === 'connected').length
  const color = { off: '', connecting: 'is-warn', auth: 'is-info', connected: 'is-ok', error: 'is-err' }
  return (
    <div className="popover-card">
      <div className="popover-head">
        <div className="popover-brand"><img className="brand-image" src="/icon.png" alt="" /><div><h2 className="popover-title">{t.app}</h2><span className="popover-sub num">{masir.state?.on ? t.connectedCount(num(connected)) : t.off}</span></div></div>
        {masir.state && <Switch on={masir.state.on} disabled={!!power.turning} label={t.toggle} onChange={power.toggle} />}
      </div>
      <div className="popover-speed">
        <div className="popover-speed-cell"><span className="stat-label"><Icon name="down" small />{t.down}</span><span className="popover-speed-val num">{speedText(total.down)}</span></div>
        <div className="popover-speed-cell"><span className="stat-label"><Icon name="up" small />{t.up}</span><span className="popover-speed-val num">{speedText(total.up)}</span></div>
      </div>
      <div className="popover-exits">
        {exits.map((exit) => (
          <button key={exit.id} className="popover-exit-row" type="button" onClick={show}>
            <Dot color={exit.color} />
            <span className="popover-exit-info"><span className="popover-exit-name cut" dir="auto">{exit.name}</span><span className={`popover-exit-status ${color[exit.status]}`}>{statusText[exit.status]}</span></span>
            <span className="popover-exit-speed num">{exit.status === 'connected' ? speedText(exit.traffic.up + exit.traffic.down) : ''}</span>
          </button>
        ))}
      </div>
      <div className="popover-foot"><button className="btn btn-ghost btn-sm" type="button" onClick={show}>{t.openApp}</button><button className="btn btn-ghost btn-sm" type="button" onClick={() => call('POST', '/app/quit')}>{t.quit}</button></div>
    </div>
  )
}
