import { useEffect, useMemo, useRef, useState } from 'react'
import { blocked, call, exitGroups, knownExits, ruleName, zero, type ApiError, type AppRef, type Known, type Masir, type Rule, type SiteList, type Traffic } from './api'
import { lang, num, sizeText, speedText, t } from './i18n'
import { useActions } from './Menu'
import { StartNote } from './Packs'
import { AppIcon, Empty, ErrorText, Field, Icon, Modal, Pill, Segmented, Switch } from './ui'

const Metrics = ({ traffic }: { traffic: Traffic }) => (
  <div className="rule-metrics"><strong className="num">{speedText(traffic.up + traffic.down)}</strong><span className="num">{sizeText(traffic.todayUp + traffic.todayDown)}</span></div>
)

export function ExitSelect({ id, value, exits, masir, label, onChange }: { id?: string; value: string; exits: Known[]; masir: Masir; label?: string; onChange: (id: string) => void }) {
  return (
    <select className="select" id={id} aria-label={label} value={value} onChange={(e) => onChange(e.target.value)}>
      {exitGroups(masir.state!, exits).filter((g) => g.exits.length > 0).map((g) => <optgroup key={g.id} label={g.name}>{g.exits.map((exit) => <option key={exit.id} value={exit.id}>{exit.name}</option>)}</optgroup>)}
      <option value="block">{blocked.name}</option>
    </select>
  )
}

const listText = (list: SiteList) => `${list.name[lang]} · ${t.siteCount(num(list.sites.length))}`

export function RuleForm({ rule, preset, masir, onLists, onSave, onRemove, onClose }: {
  rule?: Rule; preset?: Partial<Rule>; masir: Masir; onLists: () => void; onSave: (rule: Rule) => Promise<void>; onRemove: (rule: Rule) => Promise<void>; onClose: () => void
}) {
  const exits = knownExits(masir.state!, masir.live)
  const [draft, setDraft] = useState<Rule>(() => rule ?? { id: '', name: '', on: true, apps: [], sites: [], exit: exits[1]?.id ?? 'direct', ...preset })
  const [apps, setApps] = useState<AppRef[]>([])
  const [query, setQuery] = useState('')
  const [site, setSite] = useState('')
  const [error, setError] = useState<ApiError>()
  const set = (change: Partial<Rule>) => { setError(undefined); setDraft((old) => ({ ...old, ...change })) }

  useEffect(() => { call<AppRef[]>('GET', '/app/apps').then(setApps, () => {}) }, [])
  const chosen = new Set(draft.apps.map((a) => a.path))
  // Chosen apps stay on top. The order is fixed while the dialog is open, so rows do not jump.
  const first = useRef(new Set(chosen))
  const listed = useMemo(() => {
    const known = new Set(apps.map((a) => a.path))
    const all = [...draft.apps.filter((a) => !known.has(a.path)), ...apps]
    const q = query.trim().toLowerCase()
    return all.filter((a) => !q || a.name.toLowerCase().includes(q) || a.path.toLowerCase().includes(q)).sort((a, b) => Number(first.current.has(b.path)) - Number(first.current.has(a.path)))
  }, [apps, query, draft.apps])
  const toggle = (app: AppRef) => set({ apps: chosen.has(app.path) ? draft.apps.filter((a) => a.path !== app.path) : [...draft.apps, app] })
  const withSite = (text: string) => [...new Set([...draft.sites, ...text.split(/[\s,،]+/).map((s) => (s.includes("://") ? s.replace(/^\w+:\/\/(www\.)?([^/?#]*).*$/, "$2") : s.replace(/^www\./, ""))).filter(Boolean)])]
  const addSite = () => { if (site.trim()) { set({ sites: withSite(site) }); setSite('') } }
  const submit = () => onSave({ ...draft, sites: withSite(site) }).then(onClose, setError)

  const lists = masir.lists.filter((l) => draft.lists?.includes(l.id))
  return (
    <Modal title={rule ? t.editRule : t.addRule} onClose={onClose} onSubmit={submit}
      side={rule && <button className="btn btn-danger-ghost btn-sm" type="button" onClick={() => onRemove(rule).then(onClose, setError)}><Icon name="trash" small />{t.deleteRule}</button>}
      foot={<><button className="btn btn-primary">{t.saveRule}</button><button className="btn btn-secondary" type="button" onClick={onClose}>{t.cancel}</button></>}>
      <Field id="rule-app" label={t.apps}>
        <div className="input-with-icon"><Icon name="search" small /><input className="input" id="rule-app" placeholder={t.searchApps} value={query} onChange={(e) => setQuery(e.target.value)} onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); if (listed[0]) toggle(listed[0]) } }} /></div>
        <div className="app-picker-list">
          {listed.map((app) => (
            <button key={app.path} type="button" role="checkbox" aria-checked={chosen.has(app.path)} className={`app-picker-item${chosen.has(app.path) ? ' is-checked' : ''}`} onClick={() => toggle(app)}>
              <AppIcon path={app.path} name={app.path} /><span className="cut" dir="auto">{app.name}</span><span className="check-box">{chosen.has(app.path) && <Icon name="check" small />}</span>
            </button>
          ))}
          {listed.length === 0 && <p className="quiet">{t.noMatch}</p>}
        </div>
        <button className="btn btn-ghost btn-sm start" type="button" onClick={() => call<AppRef | null>('POST', '/app/pick-app').then((app) => app && !chosen.has(app.path) && set({ apps: [...draft.apps, app] }), setError)}>{t.otherApp}</button>
      </Field>
      <Field id="rule-site" label={t.sites}>
        <div className="chips-box">
          {lists.map((l) => <span className="chip-domain is-list" key={l.id}>{listText(l)}<button className="chip-remove" type="button" aria-label={t.removeItem(l.name[lang])} onClick={() => set({ lists: draft.lists!.filter((x) => x !== l.id) })}>×</button></span>)}
          {draft.sites.map((s) => <span className="chip-domain" key={s}>{s}<button className="chip-remove" type="button" aria-label={t.removeItem(s)} onClick={() => set({ sites: draft.sites.filter((x) => x !== s) })}>×</button></span>)}
          <input id="rule-site" value={site} placeholder={draft.sites.length || lists.length ? '' : 'example.com'} autoCapitalize="off" spellCheck={false} onChange={(e) => { setError(undefined); setSite(e.target.value) }} onBlur={addSite}
            onKeyDown={(e) => {
              if ((e.key === 'Enter' || e.key === ',' || e.key === ' ' || e.key === '،') && site.trim()) { e.preventDefault(); addSite() }
              if (e.key === 'Backspace' && !site && draft.sites.length) set({ sites: draft.sites.slice(0, -1) })
            }} />
        </div>
        {!rule && !preset && <button className="btn btn-ghost btn-sm start" type="button" onClick={onLists}>{t.fromLists}</button>}
        {draft.apps.length > 0 && (draft.sites.length > 0 || lists.length > 0 || site) && <Segmented label={t.match} value={draft.both ? 'both' : 'either'} options={[['either', t.matchEither], ['both', t.matchBoth]]} onChange={(match) => set({ both: match === 'both' })} />}
      </Field>
      <div className="form-row">
        <Field id="rule-exit" label={t.via}><ExitSelect id="rule-exit" value={draft.exit} exits={exits} masir={masir} onChange={(exit) => set({ exit })} /></Field>
        <Field id="rule-name" label={t.name} optional><input className="input" id="rule-name" value={draft.name ?? ''} onChange={(e) => set({ name: e.target.value })} /></Field>
      </div>
      <ErrorText error={error} />
    </Modal>
  )
}

export function Rules({ masir }: { masir: Masir }) {
  const actions = useActions()
  const state = masir.state!
  const [dragged, setDragged] = useState<string>()
  const [order, setOrder] = useState<string[]>()
  const exits = knownExits(state, masir.live)
  const rules = order ? order.map((id) => state.rules.find((r) => r.id === id)).filter((r) => !!r) : state.rules
  const save = (ids: string[]) => masir.change('PUT', '/api/rules', ids).finally(() => setOrder(undefined))
  const moved = (ids: string[], id: string, to: number) => { const next = ids.filter((x) => x !== id); next.splice(to, 0, id); return next }
  const ids = rules.map((r) => r.id)
  const list = useRef<HTMLDivElement>(null)
  // The drop position is the number of other rows whose middle is above the pointer.
  const drag = (id: string) => {
    let next: string[] | undefined
    const move = (e: PointerEvent) => {
      const others = [...list.current!.querySelectorAll('[data-rule]')].filter((row) => row.getAttribute('data-rule') !== id)
      next = moved(ids, id, others.filter((row) => { const box = row.getBoundingClientRect(); return box.top + box.height / 2 < e.clientY }).length)
      setOrder(next)
    }
    const end = (e: PointerEvent) => {
      window.removeEventListener('pointermove', move); window.removeEventListener('pointerup', end); window.removeEventListener('pointercancel', end)
      setDragged(undefined)
      if (e.type === 'pointerup' && next && next.join() !== ids.join()) save(next)
      else setOrder(undefined)
    }
    window.addEventListener('pointermove', move); window.addEventListener('pointerup', end); window.addEventListener('pointercancel', end)
    setDragged(id)
  }
  return (
    <div className="page-body">
      {state.rules.length > 1 && <p className="rule-hint">{t.rulesHint}</p>}
      {state.rules.length === 0 && <StartNote onOpen={actions.addPacks} />}
      {state.rules.length === 0 && (
        <Empty image="/empty-rules.png" title={t.emptyRules} text={t.emptyRulesText}>
          <button className="btn btn-primary" type="button" onClick={() => actions.editRule()}><Icon name="plus" small />{t.addRule}</button>
        </Empty>
      )}
      <div className="rule-list" ref={list}>
        {rules.map((rule, i) => {
          const shown = rule.sites.length > 10 ? 1 : 3 // many sites stay on one line
          const lists = masir.lists.filter((l) => rule.lists?.includes(l.id))
          const exit = rule.exit === 'block' ? blocked : exits.find((e) => e.id === rule.exit) ?? blocked
          return (
            <div key={rule.id} data-rule={rule.id} className={`rule-row${rule.on ? '' : ' is-disabled'}${dragged === rule.id ? ' is-dragged' : ''}`} onContextMenu={(e) => actions.rule(e, rule)}>
              <button className="rule-drag" type="button" aria-label={`${t.move}: ${ruleName(rule)}`} onPointerDown={(e) => { if (e.button === 0) drag(rule.id) }}
                onKeyDown={(e) => { const to = e.key === 'ArrowUp' ? i - 1 : e.key === 'ArrowDown' ? i + 1 : -1; if (to >= 0 && to < ids.length) { e.preventDefault(); save(moved(ids, rule.id, to)) } }}>
                <Icon name="drag" small />
              </button>
              <span className="rule-order num">{num(i + 1)}</span>
              <Switch on={rule.on} label={ruleName(rule)} onChange={(on) => masir.change('PUT', `/api/rules/${rule.id}`, { ...rule, on })} />
              <div className="rule-match">
                <div className="rule-match-top">
                  {rule.apps.length > 0 && <div className="rule-apps">{rule.apps.slice(0, 4).map((a) => <AppIcon key={a.path} path={a.path} name={a.name} />)}</div>}
                  {(rule.name || rule.apps.length > 0) && <span className="rule-name cut" dir="auto">{rule.name || ruleName({ ...rule, sites: [], lists: [] })}</span>}
                </div>
                {rule.sites.length + lists.length > 0 && <div className="rule-domains">{rule.both && rule.apps.length > 0 && <span className="quiet">{t.onlyOn}</span>}{lists.map((l) => <span className="chip-domain is-list" key={l.id}>{rule.name?.endsWith(l.name[lang]) ? t.siteCount(num(l.sites.length)) : listText(l)}</span>)}{rule.sites.slice(0, shown).map((s) => <span className="chip-domain" key={s}>{s}</span>)}{rule.sites.length > shown && <span className="chip-domain num">+{num(rule.sites.length - shown)}</span>}</div>}
              </div>
              <div className="cut-box"><Pill exit={exit} /></div>
              <Metrics traffic={masir.live?.rules[rule.id] ?? zero} />
              <button className="btn btn-icon" type="button" aria-label={`${t.edit} ${ruleName(rule)}`} onClick={() => actions.editRule(rule)}><Icon name="edit" small /></button>
            </div>
          )
        })}
        <div className="rule-row is-default">
          <span /><span /><span />
          <div className="rule-match"><span className="rule-name">{t.everythingElse}</span></div>
          <ExitSelect value={state.defaultExit} exits={exits} masir={masir} label={t.defaultExit} onChange={(defaultExit) => masir.change('PATCH', '/api/state', { defaultExit })} />
          <Metrics traffic={masir.live?.rules[''] ?? zero} />
          <span />
        </div>
      </div>
    </div>
  )
}
