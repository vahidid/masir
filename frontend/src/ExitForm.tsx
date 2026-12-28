import { useEffect, useRef, useState } from 'react'
import { call, type ApiError, type Exit, type FoundLink, type Kind, type Masir, type VPNFile } from './api'
import { num, t } from './i18n'
import { ErrorText, Field, Icon, Modal, Switch, exitStyle } from './ui'

export const kindName: Record<Kind, string> = {
  direct: t.kindDirect, interface: t.kindInterface, v2ray: t.kindV2ray, openvpn: t.kindOpenvpn, fortinet: t.kindFortinet, openconnect: t.kindOpenconnect, wireguard: t.kindWireguard, netbird: t.kindNetbird,
}
type Choice = Kind | 'sub'
const choices: [string, [Choice, string][]][] = [
  [t.groupV2ray, [['sub', 'list'], ['v2ray', 'link']]],
  [t.groupVpn, [['fortinet', 'server'], ['openconnect', 'server'], ['openvpn', 'file'], ['wireguard', 'file'], ['netbird', 'server']]],
  [t.groupNet, [['direct', 'dns'], ['interface', 'cable']]],
]
const isAddress = (text = '') => /^https?:\/\/\S+$/.test(text.trim())
const protocols: [string, string][] = [['anyconnect', 'Cisco AnyConnect / ocserv'], ['gp', 'Palo Alto GlobalProtect'], ['pulse', 'Ivanti / Pulse Secure'], ['f5', 'F5 BIG-IP'], ['nc', 'Juniper Network Connect']]

/** The first colour that no exit uses yet. */
function freeColor(masir: Masir) {
  const used = new Set(masir.state!.exits.map((e) => e.color))
  return [2, 4, 5, 3, 6, 7, 8, 1].find((c) => !used.has(c)) ?? 2
}

export function ExitForm({ exit, masir, onDone, onClose }: { exit?: Exit; masir: Masir; onDone: (text: string) => void; onClose: () => void }) {
  const [draft, setDraft] = useState<Exit>(() => exit ?? { id: '', name: '', color: freeColor(masir), kind: 'v2ray', on: true, autoInternal: true })
  const [named, setNamed] = useState(!!exit)
  const [found, setFound] = useState<FoundLink[]>([])
  const [picked, setPicked] = useState<Set<number>>(new Set())
  const [file, setFile] = useState<{ name: string; needPassword: boolean }>()
  const [dragging, setDragging] = useState(false)
  const [cards, setCards] = useState<{ name: string; device: string }[]>()
  const [error, setError] = useState<ApiError>()
  const [busy, setBusy] = useState(false)
  const reading = useRef(0)
  const [isSub, setIsSub] = useState(!exit) // a subscription, not the link of one server
  const choice: Choice = draft.kind === 'v2ray' && isSub ? 'sub' : draft.kind

  const set = (change: Partial<Exit>) => { setError(undefined); setDraft((old) => ({ ...old, ...change })) }
  const suggest = (name: string) => { if (!named && name) setDraft((old) => ({ ...old, name })) }
  const isVPN = !['direct', 'interface', 'v2ray'].includes(draft.kind)

  useEffect(() => {
    if (draft.kind === 'interface' && !cards) call<{ name: string; device: string }[]>('GET', '/app/cards').then(setCards, () => setCards([]))
    if (draft.kind === 'netbird' && !exit && !draft.server) { // most people here have the NetBird app
      call<string>('GET', '/app/netbird').then((server) => server && setDraft((old) => (old.server ? old : { ...old, server })), () => {})
    }
  }, [draft.kind])

  useEffect(() => { // read the link while the user pastes it
    const text = draft.link?.trim()
    const id = ++reading.current
    setFound([])
    if (draft.kind !== 'v2ray' || !text) return
    const timer = setTimeout(async () => {
      try {
        const links = await call<FoundLink[]>('POST', '/api/import/links', text)
        if (id !== reading.current) return
        setFound(links)
        setPicked(new Set(links.length > 20 ? [0] : links.map((_, i) => i)))
        if (links.length === 1) suggest(links[0].name)
      } catch (e) {
        if (id === reading.current) setError(e as ApiError)
      }
    }, 350)
    return () => clearTimeout(timer)
  }, [draft.link, draft.kind])

  const useFile = (result: VPNFile) => {
    set({ kind: result.kind, config: result.config, username: result.username || draft.username })
    setFile({ name: result.name, needPassword: result.needPassword })
    suggest(result.name.replace(/\.(ovpn|conf)$/i, ''))
  }
  const pick = () => call<VPNFile | null>('POST', '/app/config').then((r) => r && useFile(r), setError)
  const drop = async (e: React.DragEvent) => {
    e.preventDefault()
    setDragging(false)
    const dropped = e.dataTransfer.files[0]
    if (!dropped) return
    try {
      const config = await dropped.text()
      useFile({ name: dropped.name, config, ...(await call<Omit<VPNFile, 'name' | 'config'>>('POST', '/api/import/config', config)) })
    } catch (e) { setError(e as ApiError) }
  }

  const choose = (next: Choice) => {
    setIsSub(next === 'sub')
    setFile(undefined)
    set({ kind: next === 'sub' ? 'v2ray' : next, server: undefined, config: undefined, password: undefined, ...(named ? {} : { name: next === 'netbird' ? 'NetBird' : '' }) })
  }

  const submit = async () => {
    setBusy(true)
    try {
      if (exit) await masir.change('PUT', `/api/exits/${exit.id}`, draft)
      else if (choice === 'sub') {
        const before = masir.state!.subs.length
        const next = await masir.change('POST', '/api/subs', { url: draft.link?.trim() ?? '', name: named ? draft.name : '' })
        const sub = next.subs[before]
        if (sub) onDone(t.subReady(sub.name, num(next.exits.filter((e) => e.sub === sub.id).length)))
      } else if (draft.kind === 'v2ray' && found.length > 0) {
        const chosen = found.filter((_, i) => picked.has(i))
        const start = draft.color
        await masir.change('POST', '/api/exits', chosen.map((link, i) => ({
          ...draft, link: link.link, name: found.length === 1 ? draft.name || link.name : link.name, color: ((start - 1 + i) % 8) + 1, on: i === 0,
        })))
      } else await masir.change('POST', '/api/exits', [draft])
      onClose()
    } catch (e) { setError(e as ApiError) } finally { setBusy(false) }
  }

  const text = (key: 'server' | 'username' | 'group' | 'dns', label: string, optional = false, placeholder = '') => (
    <Field id={`exit-${key}`} label={label} optional={optional}>
      <input className="input ltr" id={`exit-${key}`} value={draft[key] ?? ''} placeholder={placeholder} autoComplete="off" autoCapitalize="off" spellCheck={false}
        onChange={(e) => { set({ [key]: e.target.value }); if (key === 'server') suggest(e.target.value.replace(/^https:\/\//, '').split(/[:/]/)[0]) }} />
    </Field>
  )
  const secret = (key: 'password' | 'totp', label: string, optional = false) => (
    <Field id={`exit-${key}`} label={label} optional={optional}>
      <input className="input ltr" id={`exit-${key}`} type="password" value={draft[key] ?? ''} placeholder={exit?.has?.[key] ? t.passwordSaved : ''} autoComplete="off" onChange={(e) => set({ [key]: e.target.value })} />
    </Field>
  )

  return (
    <Modal title={exit ? t.editExit : t.addExit} sub={exit && kindName[exit.kind]} onClose={onClose} onSubmit={submit}
      foot={<><button className="btn btn-primary" disabled={busy || (choice !== 'sub' && found.length > 1 && picked.size === 0)}>{exit ? t.save : choice === 'sub' ? (busy ? t.checking : t.addSub) : found.length > 1 ? `${t.add} (${num(picked.size)})` : t.add}</button><button className="btn btn-secondary" type="button" onClick={onClose}>{t.cancel}</button></>}>
      {!exit && (
        <div className="type-groups">
          {choices.map(([title, list]) => (
            <div key={title} className="type-group" role="group" aria-label={title}>
              <span className="field-label">{title}</span>
              {list.map(([kind, icon]) => (
                <button key={kind} type="button" className={`type-tile${kind === choice ? ' is-selected' : ''}`} aria-pressed={kind === choice}
                  onClick={() => kind !== choice && choose(kind)}><Icon name={icon} small /><span>{kind === 'sub' ? t.subscription : kind === 'v2ray' ? t.oneServer : kindName[kind]}</span></button>
              ))}
            </div>
          ))}
        </div>
      )}

      {draft.kind === 'v2ray' && !exit?.sub && (
        <Field id="exit-link" label={choice === 'sub' ? t.subLink : t.link}>
          <textarea className="textarea ltr" id="exit-link" value={draft.link ?? ''} placeholder={exit ? t.passwordSaved : choice === 'sub' ? 'https://' : 'vless://  vmess://  trojan://  ss://'} spellCheck={false}
            onChange={(e) => { if (!exit && e.target.value.trim()) setIsSub(isAddress(e.target.value)); set({ link: e.target.value }) }} />
        </Field>
      )}
      {!exit && found.length > (choice === 'sub' ? 0 : 1) && (
        <div className="field">
          <span className="field-label">{t.links(num(found.length))}</span>
          <div className="link-list">
            {found.map((link, i) => (
              <label key={i} className="link-item">
                {choice !== 'sub' && <input type="checkbox" checked={picked.has(i)} onChange={() => setPicked((old) => { const next = new Set(old); if (!next.delete(i)) next.add(i); return next })} />}
                <span className="cut" dir="auto">{link.name}</span><span className="exit-type ltr">{link.protocol} · {link.network}</span>
              </label>
            ))}
          </div>
        </div>
      )}

      {(draft.kind === 'openvpn' || draft.kind === 'wireguard') && (
        <button type="button" className={`dropzone${file || exit ? ' has-file' : ''}${dragging ? ' is-over' : ''}`} onClick={pick} onDragOver={(e) => { e.preventDefault(); setDragging(true) }} onDragLeave={() => setDragging(false)} onDrop={drop}>
          <Icon name="file" />
          <strong><bdi>{file?.name ?? (exit ? t.fileSaved : t.pickFile(draft.kind === 'openvpn' ? '.ovpn' : '.conf'))}</bdi></strong>
          <span>{file || exit ? t.changeFile : t.dropFile}</span>
        </button>
      )}
      {draft.kind === 'wireguard' && !file && (
        <Field id="exit-config" label={t.pasteConfig}>
          <textarea className="textarea ltr" id="exit-config" value={draft.config ?? ''} placeholder={exit ? t.passwordSaved : '[Interface]'} autoCapitalize="off" spellCheck={false} onChange={(e) => set({ config: e.target.value })} />
        </Field>
      )}
      {draft.kind === 'netbird' && (
        <>
          {text('server', t.netbirdServer, true, 'https://api.netbird.io')}
          <div>{secret('password', t.setupKey, true)}<p className="quiet">{t.setupKeyHint}</p></div>
        </>
      )}
      {draft.kind === 'openconnect' && (
        <Field id="exit-protocol" label={t.protocol}>
          <select className="select" id="exit-protocol" value={draft.protocol || 'anyconnect'} onChange={(e) => set({ protocol: e.target.value })}>{protocols.map(([key, name]) => <option key={key} value={key}>{name}</option>)}</select>
        </Field>
      )}
      {(draft.kind === 'fortinet' || draft.kind === 'openconnect') && text('server', t.server, false, 'vpn.example.com')}
      {(draft.kind === 'fortinet' || draft.kind === 'openconnect' || (draft.kind === 'openvpn' && (file?.needPassword || exit?.username || exit?.has?.password))) && (
        <div className="form-row">{text('username', t.username)}{secret('password', t.password)}</div>
      )}
      {draft.kind === 'direct' && text('dns', t.dns, false, '1.1.1.1')}
      {draft.kind === 'interface' && (
        cards?.length === 0 ? <p className="quiet">{t.noCards}</p> : (
          <Field id="exit-card" label={t.card}>
            <select className="select" id="exit-card" value={draft.interface ?? ''} onChange={(e) => { set({ interface: e.target.value }); suggest(cards?.find((c) => c.device === e.target.value)?.name ?? '') }}>
              <option value="" disabled />
              {cards?.map((card) => <option key={card.device} value={card.device}>{card.name} ({card.device})</option>)}
            </select>
          </Field>
        )
      )}

      {(choice === 'sub' || !(found.length > 1)) && (
        <div className="form-row">
          <Field id="exit-name" label={t.name} optional={choice === 'sub'}><input className="input" id="exit-name" value={choice === 'sub' && !named ? '' : draft.name} onChange={(e) => { setNamed(true); set({ name: e.target.value }) }} /></Field>
          {choice !== 'sub' && <div className="field">
            <span className="field-label">{t.color}</span>
            <div className="color-row">
              {[1, 2, 3, 4, 5, 6, 7, 8].map((c) => <button key={c} type="button" className={`color-swatch-btn${c === draft.color ? ' is-selected' : ''}`} style={exitStyle(c)} aria-pressed={c === draft.color} aria-label={t.colorN(num(c))} onClick={() => set({ color: c })} />)}
            </div>
          </div>}
        </div>
      )}

      {(isVPN || draft.kind === 'interface') && (
        <details className="more">
          <summary>{t.more}</summary>
          <div className="more-body">
            {draft.kind === 'openconnect' && text('group', t.group, true)}
            {draft.kind === 'fortinet' && text('group', t.realm, true)}
            {(draft.kind === 'fortinet' || draft.kind === 'openconnect') && <div>{secret('totp', t.totp, true)}<p className="quiet">{t.totpHint}</p></div>}
            {text('dns', t.dnsOptional, true)}
            {isVPN && <div className="line"><span>{t.autoInternal}</span><Switch on={draft.autoInternal} label={t.autoInternal} onChange={(autoInternal) => set({ autoInternal })} /></div>}
          </div>
        </details>
      )}
      <ErrorText error={error} />
    </Modal>
  )
}
