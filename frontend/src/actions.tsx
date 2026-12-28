import { useEffect, useRef, useState } from 'react'
import { blocked, call, knownExits, ruleName, type ApiError, type AppRef, type Exit, type Known, type Masir, type Rule, type Subscription } from './api'
import { ExitForm } from './ExitForm'
import { RemoveExit, RemoveSub, SubForm } from './Exits'
import { num, t } from './i18n'
import { Menu, placeOf, type Actions, type Filter, type Item, type MenuState } from './Menu'
import { Packs } from './Packs'
import { catches, has, join, place, send, store, type Seen, type Target } from './quick'
import { RuleForm } from './Rules'

type Form = { kind: 'rule'; rule?: Rule; preset?: Partial<Rule>; seen?: Seen } | { kind: 'exit'; exit?: Exit } | { kind: 'remove'; exit: Exit } | { kind: 'packs' } | { kind: 'sub' | 'removeSub'; sub: Subscription }
type Note = { text: string; error?: boolean; undo?: Rule[] }

const bare = (host: string) => host.replace(/^www\./, '')

/** Everything that a right click can do, with its menu, its forms and its answer. */
export function useActionLayer(masir: Masir, page: string, see: (filter: Filter) => void, onSignIn: (id: string) => void) {
  const [menu, setMenu] = useState<MenuState>()
  const [form, setForm] = useState<Form>()
  const [note, setNote] = useState<Note>()
  const state = useRef(masir.state!)
  state.current = masir.state!

  useEffect(() => {
    if (!note) return
    const timer = setTimeout(() => setNote(undefined), 8000)
    return () => clearTimeout(timer)
  }, [note])

  const fail = (error: ApiError) => setNote({ text: error.message, error: true })
  const save = async (next: Rule[], text?: string) => {
    const old = state.current.rules
    await store(masir.change, old, next)
    if (text) setNote({ text, undo: old })
  }
  const quick = (next: Rule[], text: string) => void save(next, text).catch(fail)
  const change = (method: string, path: string, body?: unknown) => void masir.change(method, path, body).catch(fail)

  const covers = (rule: Rule) => masir.lists.filter((l) => rule.lists?.includes(l.id)).flatMap((l) => l.sites)
  const exits = () => [...knownExits(state.current, masir.live), blocked]
  const nameOf = (id: string) => exits().find((e) => e.id === id)?.name ?? ''
  const exitItems = (now: string | undefined, pick: (id: string) => void): Item[] => exits().sort((a, b) => rank(b) - rank(a)).flatMap((e, i, all): Item[] => [
    ...(e.id === 'block' || i > 0 && !isOn(e) && isOn(all[i - 1]) ? ['line' as const] : []),
    { label: e.name, color: e.color, checked: e.id === now, run: () => pick(e.id) },
  ])

  const isOn = (e: Known) => !!e.exit?.on || e.id === 'direct'
  const rank = (e: Known) => (e.id === 'block' ? 0 : isOn(e) ? 2 : 1)
  /** The part that apps and sites share. */
  const targetItems = (target: Target, name: string, from: Seen, extra: Item[] = []): Item[] => {
    const seen = { ...from, covers }
    const rules = state.current.rules
    const current = rules.find((r) => catches(r, seen))
    const now = current?.exit ?? (seen.rule === 'internal' ? seen.exit : state.current.defaultExit)
    const active = rules.filter((r) => r.on)
    const preset: Partial<Rule> = 'app' in target ? { apps: [target.app] } : { sites: [target.site] }
    return [
      { label: t.via, items: exitItems(now, (exit) => quick(send(state.current.rules, target, exit, seen), exit === 'block' ? t.nowBlocked(name) : t.nowVia(name, nameOf(exit)))) },
      ...(active.length > 0 ? [{
        label: t.addToRule, items: active.map((r): Item => ({
          label: ruleName(r), color: exits().find((e) => e.id === r.exit)?.color ?? 0, checked: has(r, target),
          run: () => {
            const old = state.current.rules, next = join(old, r.id, target, seen)
            const lifted = next.findIndex((x) => x.id === r.id) < old.findIndex((x) => x.id === r.id)
            quick(next, t.nowInRule(name, ruleName(r)) + (lifted ? ` ${t.ruleLifted}` : ''))
          },
        })),
      }] : []),
      { label: t.newRule, run: () => setForm({ kind: 'rule', preset, seen }) },
      ...extra,
      ...(current ? [{ label: t.editRuleOf(ruleName(current)), run: () => setForm({ kind: 'rule', rule: current }) }] : []),
    ]
  }

  const openSite = (at: ReturnType<typeof placeOf>, host: string, whole: string, site: string, seen: Seen) => {
    const again = (next: string) => () => openSite(at, host, whole, next, seen)
    const app: AppRef = { name: seen.app, path: seen.path }
    setMenu({
      ...at, title: host, items: [
        ...(whole !== host ? [{ label: t.wholeSite(whole), checked: site === whole, run: again(whole) }, { label: t.onlySite(host), checked: site === host, run: again(host) }, 'line' as const] : []),
        ...targetItems({ site }, site, seen, seen.path ? [{ label: t.newRuleIn(seen.app), run: () => setForm({ kind: 'rule', preset: { sites: [site], apps: [app], both: true }, seen }) }] : []),
        'line',
        { label: t.copyAddress, run: () => void call('POST', '/app/copy', host).then(() => setNote({ text: t.copied }), fail) },
      ],
    })
  }

  const actions: Actions = {
    app: (e, seen) => {
      e.preventDefault()
      if (!seen.path) return see({})
      const app = { name: seen.app, path: seen.path }
      setMenu({
        ...placeOf(e), title: seen.app, items: [
          ...targetItems({ app }, seen.app, { path: seen.path, app: seen.app }),
          'line',
          ...(page === 'traffic' ? [] : [{ label: t.seeTraffic, run: () => see({ query: seen.app }) }]),
          { label: t.inFinder, run: () => void call('POST', '/app/reveal', seen.path).catch(fail) },
        ],
      })
    },
    site: (e, seen) => {
      e.preventDefault()
      const at = placeOf(e), host = bare(seen.host)
      call<string>('GET', `/app/site?host=${encodeURIComponent(host)}`).catch(() => host).then((whole) => openSite(at, host, whole, whole, seen))
    },
    exit: (e, exit) => {
      e.preventDefault()
      const config = exit.exit, on = state.current.on
      const items: Item[] = [
        ...(config && exit.status === 'auth' ? [{ label: exit.live?.challenge?.browser ? t.signIn : t.enterCode, run: () => onSignIn(exit.id) }] : []),
        ...(config ? [{ label: config.on ? t.disconnect : t.connect, run: () => change('PATCH', `/api/exits/${exit.id}`, { on: !config.on }) }] : []),
        ...(exit.status === 'connected' && exit.id !== 'block' && on ? [{ label: t.test, run: () => void test(exit) }] : []),
        ...(exit.id !== 'block' && state.current.defaultExit !== exit.id ? [{ label: t.makeDefault, run: () => change('PATCH', '/api/state', { defaultExit: exit.id }) }] : []),
        { label: t.newRuleVia, run: () => setForm({ kind: 'rule', preset: { exit: exit.id } }) },
        { label: t.seeTraffic, run: () => see({ only: exit.id }) },
        ...(config ? ['line' as const, { label: `${t.edit}…`, run: () => actions.editExit(config) }, ...(config.sub && !config.gone ? [] : [{ label: `${t.remove}…`, danger: true, run: () => actions.removeExit(config) }])] : []),
      ]
      setMenu({ ...placeOf(e), title: exit.name, items })
    },
    rule: (e, rule) => {
      e.preventDefault()
      const put = (next: Partial<Rule>) => change('PUT', `/api/rules/${rule.id}`, { ...rule, ...next })
      const first = state.current.rules[0]?.id === rule.id
      setMenu({
        ...placeOf(e), title: ruleName(rule), items: [
          { label: t.via, items: exitItems(rule.exit, (exit) => put({ exit })) },
          { label: `${t.edit}…`, run: () => actions.editRule(rule) },
          { label: rule.on ? t.turnOff : t.turnOn, run: () => put({ on: !rule.on }) },
          ...(first ? [] : [{ label: t.toTop, run: () => change('PUT', '/api/rules', [rule.id, ...state.current.rules.map((r) => r.id).filter((id) => id !== rule.id)]) }]),
          'line',
          { label: t.deleteRule, danger: true, run: () => void removeRule(rule).catch(fail) },
        ],
      })
    },
    sub: (e, sub) => {
      e.preventDefault()
      setMenu({
        ...placeOf(e), title: sub.name, items: [
          { label: t.updateSub, run: () => void actions.updateSub(sub) },
          { label: `${t.edit}…`, run: () => setForm({ kind: 'sub', sub }) },
          'line',
          { label: `${t.removeSub}…`, danger: true, run: () => setForm({ kind: 'removeSub', sub }) },
        ],
      })
    },
    updateSub: async (sub) => {
      const before = new Set(state.current.exits.filter((x) => x.sub === sub.id).map((x) => x.id))
      try {
        const mine = (await masir.change('POST', `/api/subs/${sub.id}/update`)).exits.filter((x) => x.sub === sub.id && !x.gone)
        const added = mine.filter((x) => !before.has(x.id)).length
        setNote({ text: t.subUpdated(num(mine.length)) + (added > 0 ? ` ${t.subAdded(num(added))}` : '') })
      } catch (error) { fail(error as ApiError) }
    },
    editRule: (rule) => setForm({ kind: 'rule', rule }),
    addPacks: () => setForm({ kind: 'packs' }),
    editExit: (exit) => setForm({ kind: 'exit', exit }),
    removeExit: (exit) => setForm({ kind: 'remove', exit }),
  }

  const removeRule = (rule: Rule) => save(state.current.rules.filter((r) => r.id !== rule.id), t.ruleDeleted(ruleName(rule)))
  const test = async (exit: Known) => {
    setNote({ text: t.testing(exit.name) })
    try {
      const { latency } = await call<{ latency: number }>('POST', `/api/exits/${exit.id}/test`)
      setNote({ text: t.answered(exit.name, t.milliseconds(num(latency))) })
    } catch (error) {
      setNote({ text: (error as ApiError).code === 'unknown' ? t.live.time : (error as Error).message, error: true })
    }
  }
  const saveRule = (rule: Rule, from?: Seen) => {
    const seen = from && { ...from, covers }
    const rules = state.current.rules
    return save(rule.id ? rules.map((r) => (r.id === rule.id ? rule : r)) : seen ? place(rules, rule, seen) : [...rules, rule])
  }

  const close = () => setForm(undefined)
  const layer = (
    <>
      {form?.kind === 'rule' && <RuleForm key={form.rule?.id ?? 'new'} rule={form.rule} preset={form.preset} masir={masir} onLists={actions.addPacks} onSave={(rule) => saveRule(rule, form.seen)} onRemove={removeRule} onClose={close} />}
      {form?.kind === 'exit' && <ExitForm key={form.exit?.id ?? 'new'} exit={form.exit} masir={masir} onDone={(text) => setNote({ text })} onClose={close} />}
      {form?.kind === 'sub' && <SubForm sub={form.sub} masir={masir} onClose={close} />}
      {form?.kind === 'removeSub' && <RemoveSub sub={form.sub} masir={masir} onClose={close} />}
      {form?.kind === 'remove' && <RemoveExit exit={form.exit} masir={masir} onClose={close} />}
      {form?.kind === 'packs' && <Packs masir={masir} onClose={close} onSave={(top, bottom) => save([...top, ...state.current.rules, ...bottom], t.rulesAdded(num(top.length + bottom.length)))} />}
      {menu && <Menu key={`${menu.x},${menu.y},${menu.title}`} menu={menu} onClose={() => setMenu(undefined)} />}
      <div className="note-place" role="status">
        {note && (
          <div className={`note${note.error ? ' is-error' : ''}`}>
            <span>{note.text}</span>
            {note.undo && <button type="button" onClick={() => { const old = note.undo!; setNote(undefined); void store(masir.change, state.current.rules, old).catch(fail) }}>{t.undo}</button>}
          </div>
        )}
      </div>
    </>
  )
  return { actions, layer }
}
