import { useEffect, useRef, type ReactNode } from 'react'
import type { Known, Status } from './api'
import { t } from './i18n'

const paths: Record<string, ReactNode> = {
  overview: <><rect x="3" y="3" width="8" height="8" rx="2" /><rect x="13" y="3" width="8" height="5" rx="2" /><rect x="13" y="10" width="8" height="11" rx="2" /><rect x="3" y="13" width="8" height="8" rx="2" /></>,
  exits: <path d="M4 12h7M11 12c2.5 0 3.5-5 7-5h2M11 12c2.5 0 3.5 5 7 5h2M18 4l3 3-3 3M18 14l3 3-3 3" />,
  rules: <><path d="M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12M20 18h0" /><circle cx="16" cy="6" r="2" /><circle cx="10" cy="12" r="2" /><circle cx="18" cy="18" r="2" /></>,
  traffic: <polyline points="3 14 7 14 10 6 14 18 17 12 21 12" />,
  settings: <><path d="M4 8h2.5M11.5 8H20M4 16h8.5M17.5 16H20" /><circle cx="9" cy="8" r="2.5" /><circle cx="15" cy="16" r="2.5" /></>,
  power: <path d="M12 3.5v8M7 6.600a8 8 0 1 0 10 0" />,
  mac: <><rect x="4" y="5" width="16" height="11" rx="2" /><path d="M2 19.500h20" /></>,
  plus: <path d="M12 5v14M5 12h14" />,
  edit: <><path d="M12 20h9" /><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z" /></>,
  trash: <path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13" />,
  search: <><circle cx="11" cy="11" r="6.5" /><path d="M16 16l4.5 4.5" /></>,
  x: <path d="M18 6L6 18M6 6l12 12" />,
  down: <path d="M12 5v14M7 14l5 5 5-5" />,
  up: <path d="M12 19V5M7 10l5-5 5 5" />,
  drag: <g fill="currentColor" stroke="none">{[6, 12, 18].flatMap((y) => [9, 15].map((x) => <circle key={`${x}${y}`} cx={x} cy={y} r="1.3" />))}</g>,
  chevDown: <path d="M6 9l6 6 6-6" />,
  chevSide: <path d="M15 6l-6 6 6 6" />,
  check: <path d="M5 12.5l4.5 4.5L19 7.5" />,
  link: <><path d="M10 13a4.5 4.5 0 0 0 6.4.400l2.2-2.2a4.5 4.5 0 0 0-6.4-6.4L11 6" /><path d="M14 11a4.5 4.5 0 0 0-6.4-.4L5.4 12.8a4.5 4.5 0 0 0 6.4 6.4L13 18" /></>,
  file: <path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8zM14 3v5h5" />,
  server: <><rect x="3" y="4" width="18" height="6.5" rx="2" /><rect x="3" y="13.5" width="18" height="6.5" rx="2" /><g fill="currentColor" stroke="none"><circle cx="7.5" cy="7.250" r="1" /><circle cx="7.5" cy="16.750" r="1" /></g></>,
  cable: <><rect x="5" y="4" width="14" height="10" rx="2" /><path d="M9 14v3M15 14v3M7 20h10" /></>,
  dns: <><circle cx="6" cy="12" r="2.2" /><circle cx="18" cy="7" r="2.2" /><circle cx="18" cy="17" r="2.2" /><path d="M8.2 11.1l7.6-3.2M8.2 12.9l7.6 3.2" /></>,
  external: <path d="M14 5h5v5M19 5l-8 8M18 14v4a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4" />,
  pause: <><rect x="6" y="5" width="4" height="14" rx="1" /><rect x="14" y="5" width="4" height="14" rx="1" /></>,
  play: <polygon points="8 6 19 12 8 18 8 6" />,
  list: <><path d="M10 6h10M10 12h10M10 18h10" /><path d="M3.500 6l1.200 1.200L7 5M3.500 12l1.200 1.200L7 11M3.500 18l1.200 1.200L7 17" /></>,
  more: <g fill="currentColor" stroke="none">{[5.5, 12, 18.5].map((x) => <circle key={x} cx={x} cy="12" r="1.6" />)}</g>,
  refresh: <path d="M20 11a8 8 0 0 0-14.500-3.500L4 9M4 4v5h5M4 13a8 8 0 0 0 14.500 3.500L20 15M20 20v-5h-5" />,
  gauge: <path d="M4.5 17a8.5 8.5 0 1 1 15 0M12 14l3.5-4.5" />,
  app: <><rect x="4" y="4" width="16" height="16" rx="4.5" /><path d="M9 12h6" /></>,
}

export function Icon({ name, small }: { name: string; small?: boolean }) {
  return <svg className={`icon${small ? ' icon-sm' : ''}${name === 'chevSide' ? ' icon-disclosure' : ''}`} viewBox="0 0 24 24" aria-hidden="true">{paths[name]}</svg>
}

export function Switch({ on, label, disabled, onChange }: { on: boolean; label: string; disabled?: boolean; onChange: (on: boolean) => void }) {
  return (
    <button className="switch" type="button" role="switch" aria-checked={on} aria-label={label} disabled={disabled} onClick={() => onChange(!on)}>
      <span className="switch-knob" />
    </button>
  )
}

export function AppIcon({ path, name, small = true }: { path: string; name: string; small?: boolean }) {
  return (
    <span className={`app-icon${small ? ' app-icon-sm' : ''}`} title={name}>
      {path ? <img src={`/app/icon?path=${encodeURIComponent(path)}`} alt="" /> : <Icon name="app" small />}
    </span>
  )
}

export const exitColor = (color: number) => (color > 0 ? `var(--exit-${color})` : 'var(--status-off)')
export const exitStyle = (color: number) => (color > 0
  ? { '--exit-color': exitColor(color), '--exit-bg': `var(--exit-${color}-soft)` }
  : { '--exit-color': 'var(--status-off)', '--exit-bg': 'var(--status-off-bg)' }) as React.CSSProperties

export const Dot = ({ color }: { color: number }) => <span className="exit-dot" style={exitStyle(color)} />
export const Pill = ({ exit }: { exit: Known }) => <span className="exit-pill" style={exitStyle(exit.color)}><Dot color={exit.color} /><span className="cut" dir="auto">{exit.name}</span></span>

/** The speed of one exit in the last minute. */
export function Trail({ values, color }: { values: number[]; color: number }) {
  const top = Math.max(12_500, ...values)
  const line = values.map((v, i) => `${(i * 120) / (values.length - 1)},${(27 - (v / top) * 24).toFixed(1)}`).join(' ')
  return (
    <svg className="trail" viewBox="0 0 120 28" preserveAspectRatio="none" aria-hidden="true" style={exitStyle(color)}>
      <polygon points={`0,28 ${line} 120,28`} />
      <polyline points={line} />
    </svg>
  )
}

export const statusText: Record<Status, string> = { off: t.statusOff, connecting: t.statusConnecting, auth: t.statusAuth, connected: t.statusConnected, error: t.statusError }
const statusClass: Record<Status, string> = { off: 'badge-off', connecting: 'badge-warn', auth: 'badge-info', connected: 'badge-ok', error: 'badge-err' }

export function Badge({ status, text }: { status: Status; text?: string }) {
  return (
    <span className={`badge ${statusClass[status]}`}>
      {status === 'connecting' ? <span className="spinner" aria-hidden="true" /> : <span className="badge-dot" />}
      {text ?? statusText[status]}
    </span>
  )
}

export function Modal({ title, sub, color, small, foot, side, onClose, onSubmit, children }: {
  title: string; sub?: ReactNode; color?: number; small?: boolean; foot?: ReactNode; side?: ReactNode
  onClose: () => void; onSubmit?: () => void; children: ReactNode
}) {
  const dialog = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const element = dialog.current!
    element.showModal()
    element.querySelector<HTMLElement>('.modal-body :is(input, textarea, select, [aria-pressed="true"])')?.focus()
    return () => element.close()
  }, [])
  return (
    <dialog ref={dialog} className="dialog" aria-label={title} onCancel={(e) => { e.preventDefault(); onClose() }}>
      <form className={`modal${small ? ' is-sm' : ''}`} noValidate onSubmit={(e) => { e.preventDefault(); onSubmit?.() }}>
        <div className="modal-head">
          <div className="exit-identity">
            {color !== undefined && <span className="exit-swatch" style={exitStyle(color)} />}
            <div><h2 className="modal-title">{title}</h2>{sub && <span className="exit-type">{sub}</span>}</div>
          </div>
          <button className="btn btn-icon" type="button" aria-label={t.close} onClick={onClose}><Icon name="x" small /></button>
        </div>
        <div className="modal-body">{children}</div>
        {foot && <div className="modal-foot"><span>{side}</span><div className="modal-foot-primary">{foot}</div></div>}
      </form>
    </dialog>
  )
}

export function Field({ id, label, optional, error, children }: { id?: string; label: string; optional?: boolean; error?: string; children: ReactNode }) {
  return (
    <div className="field">
      <label className="field-label" htmlFor={id}>{label}{optional && <> <span className="field-optional">{t.optional}</span></>}</label>
      {children}
      {error && <p className="field-error" role="alert">{error}</p>}
    </div>
  )
}

export function ErrorText({ error }: { error?: Error }) {
  const box = useRef<HTMLDivElement>(null)
  useEffect(() => { box.current?.scrollIntoView({ block: 'nearest' }) }, [error]) // it can be below the fold of a long form
  return error ? (
    <div className="field-error" role="alert" ref={box}>
      {error.message}
      {typeof error.cause === 'string' && error.cause && <span className="error-detail" dir="ltr">{error.cause}</span>}
    </div>
  ) : null
}

export function Segmented<T extends string>({ value, options, label, onChange }: { value: T; options: [T, string][]; label: string; onChange: (value: T) => void }) {
  return (
    <div className="segmented" role="group" aria-label={label}>
      {options.map(([key, text]) => <button key={key} type="button" className={`segmented-item${key === value ? ' is-active' : ''}`} aria-pressed={key === value} onClick={() => onChange(key)}>{text}</button>)}
    </div>
  )
}

export function Empty({ image, title, text, children }: { image: string; title: string; text: string; children?: ReactNode }) {
  return (
    <section className="card empty-state">
      <img className="empty-image" src={image} alt="" />
      <h2 className="empty-state-title">{title}</h2>
      <p className="empty-state-desc">{text}</p>
      {children}
    </section>
  )
}
