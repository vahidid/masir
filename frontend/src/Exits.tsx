import { useEffect, useState } from 'react'
import { call, categoryOf, exitGroups, knownExits, type ApiError, type Category, type Certificate, type Exit, type ExitGroup, type Known, type Masir, type Subscription } from './api'
import { ago, date, liveError, num, sizeText, speedText, t } from './i18n'
import { kindName } from './ExitForm'
import { menuButton, useActions } from './Menu'
import { Empty, ErrorText, Field, Icon, Modal, Switch, Trail, exitStyle, statusText } from './ui'

function CertificateCheck({ exit, masir, onClose }: { exit: Exit; masir: Masir; onClose: () => void }) {
  const [found, setFound] = useState<Certificate>()
  const [error, setError] = useState<ApiError>()
  useEffect(() => { call<Certificate>('POST', '/api/certificate', exit.server).then(setFound, setError) }, [exit.server])
  return (
    <Modal title={t.certTitle} sub={<bdi>{exit.server}</bdi>} color={exit.color} onClose={onClose}
      onSubmit={() => found && masir.change('PUT', `/api/exits/${exit.id}`, { ...exit, trustedPin: found.pin }).then(onClose, setError)}
      foot={<><button className="btn btn-primary" disabled={!found}>{t.trust}</button><button className="btn btn-secondary" type="button" onClick={onClose}>{t.cancel}</button></>}>
      <p className="plain">{t.certText}</p>
      {!found && !error && <span className="spinner" aria-label={t.loading} />}
      {found && (
        <dl className="facts">
          <dt>{t.certOwner}</dt><dd dir="ltr">{found.subject}</dd>
          <dt>{t.certExpires}</dt><dd>{date(found.expires)}</dd>
          <dt>{t.certFingerprint}</dt><dd dir="ltr" className="mono">{found.sha256}</dd>
        </dl>
      )}
      <ErrorText error={error} />
    </Modal>
  )
}

type Test = number | 'busy' | 'failed'

function Row({ exit, masir, isDefault, test, onTest, onSignIn, onCertificate }: {
  exit: Known; masir: Masir; isDefault: boolean; test?: Test; onTest: () => void; onSignIn: () => void; onCertificate: () => void
}) {
  const actions = useActions()
  const [busy, setBusy] = useState(false)
  const config = exit.exit
  const running = masir.state!.on
  const status = config?.on && !running ? 'off' : exit.status
  const rules = masir.state!.rules.filter((r) => r.exit === exit.id).length
  const power = (on: boolean) => { setBusy(true); masir.change('PATCH', `/api/exits/${exit.id}`, { on }).catch(() => {}).finally(() => setBusy(false)) }
  const canTest = running && (status === 'connected' || config?.kind === 'v2ray')
  const facts = [
    config && config.kind !== 'v2ray' && kindName[config.kind], isDefault && t.isDefault, rules > 0 && t.ruleCount(num(rules)), config?.gone && t.serverGone, config?.asksCode && status === 'off' && t.asksCode,
  ].filter(Boolean).join(' · ')
  return (
    <div className={`exit-row is-${status}`} onContextMenu={(e) => actions.exit(e, exit)}>
      {config ? <Switch on={config.on} disabled={busy} label={exit.name} onChange={power} /> : <span className="exit-always"><Icon name="check" small /></span>}
      <span className="exit-swatch" style={exitStyle(exit.color)} />
      <div className="cut-box">
        <h3 className="exit-name cut" dir="auto">{exit.name}</h3>
        <p className="exit-facts cut"><span className="exit-state">{statusText[status]}</span>{facts && ` · ${facts}`}</p>
      </div>
      {status === 'auth' ? <button className="btn btn-primary btn-sm exit-act" type="button" onClick={onSignIn}>{exit.live?.challenge?.browser ? t.signIn : t.enterCode}</button>
        : status === 'error' ? (exit.live?.certError
          ? <button className="btn btn-primary btn-sm exit-act" type="button" onClick={onCertificate}>{t.checkCert}</button>
          : <button className="btn btn-secondary btn-sm exit-act" type="button" onClick={() => call('POST', `/api/exits/${exit.id}/restart`)}>{t.retry}</button>)
          : <div className="exit-use">
            {status === 'connected' && <Trail values={masir.trails[exit.id] ?? [0, 0]} color={exit.color} />}
            {(status === 'connected' || exit.traffic.todayUp + exit.traffic.todayDown > 0) && <span className="rule-metrics"><strong className="num">{status === 'connected' ? speedText(exit.traffic.up + exit.traffic.down) : ''}</strong><span className="num">{t.today} {sizeText(exit.traffic.todayUp + exit.traffic.todayDown)}</span></span>}
          </div>}
      <button className={`btn btn-ghost btn-sm exit-test${test === 'failed' ? ' is-err' : ''}`} type="button" title={t.test} aria-label={`${t.test}: ${exit.name}`} disabled={!canTest || test === 'busy'} onClick={onTest}>
        {test === 'busy' ? <span className="spinner" /> : typeof test === 'number' ? <span className="num">{t.milliseconds(num(test))}</span> : test === 'failed' ? t.noAnswer : <Icon name="gauge" small />}
      </button>
      <button className="btn btn-icon" type="button" aria-label={t.actionsOf(exit.name)} {...menuButton((e) => { e.stopPropagation(); actions.exit(e, exit) })}><Icon name="more" small /></button>
      {status === 'error' && exit.live?.error && <details className="exit-note"><summary>{liveError(exit.live.error)}</summary><p dir="ltr" className="error-detail">{exit.live.error}</p></details>}
    </div>
  )
}

function SubFacts({ sub }: { sub: Subscription }) {
  const used = sub.used ?? 0, ended = !!sub.expires && new Date(sub.expires).getTime() < Date.now()
  const share = sub.total ? Math.min(1, used / sub.total) : 0
  return (
    <div className="sub-facts">
      <bdi className="ltr">{sub.host}</bdi>
      <span className={sub.error ? 'is-err' : ''}>{sub.error ? t.subFailed(t.errors[sub.error] ?? t.errors.unknown) : t.updatedAt(ago(sub.updated))}</span>
      {(used > 0 || !!sub.total) && <span className="sub-usage">{!!sub.total && <span className={`sub-bar${share > 0.9 ? ' is-err' : ''}`} aria-hidden="true"><span style={{ width: `${share * 100}%` }} /></span>}<span className="num">{sub.total ? t.usedOf(sizeText(used), sizeText(sub.total)) : t.usedSize(sizeText(used))}</span></span>}
      {sub.expires && <span className={ended ? 'is-err' : ''}>{ended ? t.ended(date(sub.expires)) : t.until(date(sub.expires))}</span>}
    </div>
  )
}

const FEW = 8

export function RemoveExit({ exit, masir, onClose }: { exit: Exit; masir: Masir; onClose: () => void }) {
  const [error, setError] = useState<ApiError>()
  return (
    <Modal small title={t.removeExitTitle(exit.name)} onClose={onClose}
      onSubmit={() => masir.change('DELETE', `/api/exits/${exit.id}`).then(onClose, setError)}
      foot={<><button className="btn btn-danger">{t.remove}</button><button className="btn btn-secondary" type="button" onClick={onClose}>{t.cancel}</button></>}>
      <p className="plain">{t.removeExitText}</p>
      <ErrorText error={error} />
    </Modal>
  )
}

export function RemoveSub({ sub, masir, onClose }: { sub: Subscription; masir: Masir; onClose: () => void }) {
  const [error, setError] = useState<ApiError>()
  const count = masir.state!.exits.filter((e) => e.sub === sub.id).length
  return (
    <Modal small title={t.removeExitTitle(sub.name)} onClose={onClose} onSubmit={() => masir.change('DELETE', `/api/subs/${sub.id}`).then(onClose, setError)}
      foot={<><button className="btn btn-danger">{t.removeSub}</button><button className="btn btn-secondary" type="button" onClick={onClose}>{t.cancel}</button></>}>
      <p className="plain">{t.removeSubText(num(count))}</p>
      <ErrorText error={error} />
    </Modal>
  )
}

export function SubForm({ sub, masir, onClose }: { sub: Subscription; masir: Masir; onClose: () => void }) {
  const [name, setName] = useState(sub.name)
  const [url, setUrl] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<ApiError>()
  const submit = () => { setBusy(true); setError(undefined); masir.change('PUT', `/api/subs/${sub.id}`, { name, url: url.trim() }).then(onClose, (e) => { setError(e); setBusy(false) }) }
  return (
    <Modal small title={t.editSub} sub={<bdi className="ltr">{sub.host}</bdi>} onClose={onClose} onSubmit={submit}
      foot={<><button className="btn btn-primary" disabled={busy}>{busy ? t.checking : t.save}</button><button className="btn btn-secondary" type="button" onClick={onClose}>{t.cancel}</button></>}>
      <Field id="sub-name" label={t.name}><input className="input" id="sub-name" value={name} onChange={(e) => setName(e.target.value)} /></Field>
      <Field id="sub-url" label={t.newSubLink} optional><input className="input ltr" id="sub-url" value={url} placeholder={t.passwordSaved} autoComplete="off" spellCheck={false} onChange={(e) => setUrl(e.target.value)} /></Field>
      <ErrorText error={error} />
    </Modal>
  )
}

export function Exits({ masir, onSignIn }: { masir: Masir; onSignIn: (id: string) => void }) {
  const actions = useActions()
  const [checking, setChecking] = useState<Exit>()
  const [only, setOnly] = useState<'all' | 'on' | Category>('all')
  const [query, setQuery] = useState('')
  const [open, setOpen] = useState<Record<string, boolean>>({})
  const [tests, setTests] = useState<Record<string, Test>>({})
  const [order, setOrder] = useState<Record<string, string[]>>({}) // of a group after a test of all its servers: the fastest first
  const [updating, setUpdating] = useState<string>()
  const state = masir.state!
  const exits = knownExits(state, masir.live)
  const all = exitGroups(state, exits)
  const isOn = (e: Known) => !e.exit || e.exit.on
  const q = query.trim().toLowerCase()
  const groups = all.filter((g) => only === 'all' || only === 'on' || g.category === only)
    .map((g) => ({ ...g, shown: g.exits.filter((e) => (only !== 'on' || isOn(e)) && (!q || e.name.toLowerCase().includes(q) || g.name.toLowerCase().includes(q))) }))
    .filter((g) => g.shown.length > 0 || (g.sub && only !== 'on' && !q))
  const categories = [...new Set(all.map((g) => g.category))]
  const count = (key: typeof only) => exits.filter((e) => (key === 'all' ? true : key === 'on' ? isOn(e) : categoryOf(e) === key)).length

  const test = async (id: string): Promise<Test> => {
    setTests((old) => ({ ...old, [id]: 'busy' }))
    const result: Test = await call<{ latency: number }>('POST', `/api/exits/${id}/test`).then((r) => r.latency, () => 'failed' as const)
    setTests((old) => ({ ...old, [id]: result }))
    return result
  }
  const testAll = async (group: ExitGroup) => {
    const queue = group.exits.map((e) => e.id), results = new Map<string, Test>()
    setTests((old) => ({ ...old, ...Object.fromEntries(queue.map((id) => [id, 'busy' as const])) }))
    const next = async () => { for (let id = queue.shift(); id; id = queue.shift()) results.set(id, await test(id)) }
    await Promise.all(Array.from({ length: 4 }, next))
    const time = (id: string) => { const r = results.get(id); return typeof r === 'number' ? r : Infinity }
    setOrder((old) => ({ ...old, [group.id]: [...results.keys()].sort((a, b) => time(a) - time(b) || 0) }))
  }
  const update = (sub: Subscription) => { setUpdating(sub.id); actions.updateSub(sub).finally(() => setUpdating(undefined)) }

  return (
    <div className="page-body">
      {(categories.length > 1 || exits.length > FEW) && (
        <div className="traffic-toolbar">
          {exits.length > FEW && <div className="input-with-icon traffic-search"><Icon name="search" small /><input className="input" placeholder={t.searchExits} aria-label={t.searchExits} value={query} onChange={(e) => setQuery(e.target.value)} /></div>}
          <div className="traffic-filters" role="group" aria-label={t.exits}>
            {(['all', 'on', ...categories] as const).map((key) => <button key={key} className={`chip-filter${only === key ? ' is-active' : ''}`} type="button" aria-pressed={only === key} onClick={() => setOnly(key)}>{t.exitFilter[key]} <span className="num">{num(count(key))}</span></button>)}
          </div>
        </div>
      )}
      {groups.map((group) => {
        const rank = new Map(order[group.id]?.map((id, i) => [id, i]))
        const sorted = rank.size > 0 ? [...group.shown].sort((a, b) => (rank.get(a.id) ?? Infinity) - (rank.get(b.id) ?? Infinity) || 0) : group.shown
        const long = sorted.length > FEW + 2 && !q
        const visible = long && !open[group.id] ? sorted.filter((e, i) => i < FEW || isOn(e)) : sorted
        const testing = group.exits.some((e) => tests[e.id] === 'busy')
        return (
          <section className="exit-group" key={group.id} aria-label={group.name}>
            <div className="exit-group-head" onContextMenu={group.sub && ((e) => actions.sub(e, group.sub!))}>
              <div className="cut-box">
                <h2><bdi className="cut">{group.name}</bdi>{group.sub && <span className="sub-tag">{t.subscription}</span>}</h2>
                {group.sub && <SubFacts sub={group.sub} />}
              </div>
              <div className="exit-group-actions">
                {group.category === 'v2ray' && group.exits.length > 1 && <button className="btn btn-ghost btn-sm" type="button" disabled={testing || !state.on} onClick={() => testAll(group)}><Icon name="gauge" small />{testing ? t.testingAll : t.testAll}</button>}
                {group.sub && <button className="btn btn-secondary btn-sm" type="button" disabled={updating === group.sub.id} onClick={() => update(group.sub!)}><Icon name="refresh" small />{updating === group.sub.id ? t.checking : t.updateSub}</button>}
                {group.sub && <button className="btn btn-icon" type="button" aria-label={t.actionsOf(group.name)} {...menuButton((e) => { e.stopPropagation(); actions.sub(e, group.sub!) })}><Icon name="more" small /></button>}
              </div>
            </div>
            <div className="exit-list">
              {visible.map((exit) => <Row key={exit.id} exit={exit} masir={masir} isDefault={state.defaultExit === exit.id} test={tests[exit.id]} onTest={() => test(exit.id)} onSignIn={() => onSignIn(exit.id)} onCertificate={() => setChecking(exit.exit)} />)}
              {long && <button className="exit-more" type="button" aria-expanded={!!open[group.id]} onClick={() => setOpen({ ...open, [group.id]: !open[group.id] })}>{open[group.id] ? t.showFew : t.showAll(num(sorted.length))}</button>}
            </div>
          </section>
        )
      })}
      {groups.length === 0 && <p className="quiet center">{t.noMatch}</p>}
      {state.exits.length === 0 && (
        <Empty image="/empty-exits.png" title={t.emptyExits} text={t.emptyExitsText}>
          <button className="btn btn-primary" type="button" onClick={() => actions.editExit()}><Icon name="plus" small />{t.addExit}</button>
        </Empty>
      )}
      {checking && <CertificateCheck exit={checking} masir={masir} onClose={() => setChecking(undefined)} />}
    </div>
  )
}
