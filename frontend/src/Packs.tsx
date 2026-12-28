import { useState } from 'react'
import { blocked, knownExits, type ApiError, type Known, type Masir, type Rule, type SiteList } from './api'
import { lang, num, t } from './i18n'
import { ExitSelect } from './Rules'
import { ErrorText, Icon, Modal, Pill } from './ui'


const groups = ['sanctioned', 'filtered', 'other'] as const
type Group = (typeof groups)[number]

/** A good first choice: a DNS opens most sites that refuse Iran, a filtered site needs a VPN. */
function firstExit(group: Group, exits: Known[]) {
  const vpn = (e: Known) => !!e.exit && e.exit.kind !== 'direct' && e.exit.kind !== 'interface'
  const fits = (e: Known) => (group === 'sanctioned' ? e.exit?.kind === 'direct' && !!e.exit.dns : vpn(e))
  const score = (e: Known) => (fits(e) ? 4 : vpn(e) ? 2 : 0) + (e.status === 'connected' ? 1 : 0)
  return exits.filter((e) => e.exit).sort((a, b) => score(b) - score(a))[0]?.id ?? 'direct'
}

const groupOf = (list: SiteList): Group => (list.exit || !groups.includes(list.group as Group) ? 'other' : (list.group as Group))

/** Shown until the first rule exists. */
export function StartNote({ onOpen }: { onOpen: () => void }) {
  return (
    <section className="start-note" role="status">
      <Icon name="list" />
      <div><h2>{t.startTitle}</h2><p>{t.startText}</p></div>
      <button className="btn btn-primary" type="button" onClick={onOpen}>{t.seeLists}</button>
    </section>
  )
}

/** Ready lists of sites. Each chosen list becomes one rule, which follows the list when it is updated. */
export function Packs({ masir, onSave, onClose }: { masir: Masir; onSave: (top: Rule[], bottom: Rule[]) => Promise<void>; onClose: () => void }) {
  const { rules } = masir.state!
  const packs = masir.lists
  const exits = knownExits(masir.state!, masir.live)
  const [chosen, setChosen] = useState<Set<string>>(new Set())
  const [via, setVia] = useState(() => ({ sanctioned: firstExit('sanctioned', exits), filtered: firstExit('filtered', exits), other: '' }))
  const [open, setOpen] = useState<string>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<ApiError>()
  const used = new Set(rules.flatMap((r) => r.lists ?? []))
  const added = (pack: SiteList) => used.has(pack.id)
  const toggle = (ids: string[], on: boolean) => setChosen((old) => { const next = new Set(old); for (const id of ids) if (on) next.add(id); else next.delete(id); return next })
  const submit = () => {
    const make = (list: SiteList[]) => list.filter((p) => chosen.has(p.id)).map((p): Rule => {
      const group = groupOf(p)
      return { id: '', on: true, apps: [], sites: [], lists: [p.id], exit: p.exit ?? (via[group] || 'direct'), name: group === 'other' ? p.name[lang] : t.packRule(t.packs[group].short, p.name[lang]) }
    })
    setBusy(true)
    setError(undefined)
    onSave(make(packs.filter((p) => p.exit)), make(packs.filter((p) => !p.exit))).then(onClose, (e) => { setError(e); setBusy(false) })
  }
  return (
    <Modal title={t.readyLists} sub={t.readyListsText} onClose={onClose} onSubmit={submit}
      foot={<><button className="btn btn-primary" disabled={busy || chosen.size === 0}>{busy ? t.adding : chosen.size > 0 ? t.addRules(num(chosen.size)) : t.addRule}</button><button className="btn btn-secondary" type="button" onClick={onClose}>{t.cancel}</button></>}>
      {groups.map((group) => {
        const list = packs.filter((p) => groupOf(p) === group), free = list.filter((p) => !added(p)).map((p) => p.id)
        const all = free.length > 0 && free.every((id) => chosen.has(id))
        if (list.length === 0) return null
        return (
          <section className="pack-group" key={group} aria-label={t.packs[group].name}>
            <div className="pack-head">
              <div className="cut-box"><h3>{t.packs[group].name}</h3>{t.packs[group].text && <p className="quiet">{t.packs[group].text}</p>}</div>
              {group !== 'other' && <ExitSelect value={via[group]} exits={exits} masir={masir} label={`${t.packs[group].name}: ${t.via}`} onChange={(id) => setVia({ ...via, [group]: id })} />}
            </div>
            {group !== 'other' && via[group] === 'direct' && free.some((id) => chosen.has(id)) && <p className="field-error">{t.needExit}</p>}
            <div className="pack-list">
              {list.map((pack) => {
                const done = added(pack), on = done || chosen.has(pack.id)
                return (
                  <div className={`pack${on ? ' is-checked' : ''}`} key={pack.id}>
                    <div className="pack-row">
                      <button className="pack-pick" type="button" role="checkbox" aria-checked={on} disabled={done} onClick={() => toggle([pack.id], !on)}>
                        <span className="check-box">{on && <Icon name="check" small />}</span>
                        <span className="pack-name">{pack.name[lang]}</span>
                        <span className="quiet cut" dir="auto">{done ? t.inRules : pack.about.join(', ')}</span>
                      </button>
                      {pack.exit && <Pill exit={pack.exit === 'block' ? blocked : exits[0]} />}
                      <button className="btn btn-ghost btn-sm num" type="button" aria-expanded={open === pack.id} aria-label={t.sitesOf(num(pack.sites.length), pack.name[lang])} onClick={() => setOpen(open === pack.id ? undefined : pack.id)}>{t.siteCount(num(pack.sites.length))}<Icon name={open === pack.id ? 'chevDown' : 'chevSide'} small /></button>
                    </div>
                    {open === pack.id && <p className="pack-sites mono" dir="ltr">{pack.sites.map((s) => (s.includes('.') || s.includes(':') ? s : `*.${s}`)).join('  ')}</p>}
                  </div>
                )
              })}
            </div>
            {group !== 'other' && free.length > 1 && <button className="btn btn-ghost btn-sm start" type="button" onClick={() => toggle(free, !all)}>{all ? t.chooseNone : t.chooseAll}</button>}
          </section>
        )
      })}
      <ErrorText error={error} />
    </Modal>
  )
}
