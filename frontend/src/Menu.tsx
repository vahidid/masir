import { createContext, useContext, useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent, type MouseEvent } from 'react'
import type { Exit, Known, Rule, Subscription } from './api'
import type { Seen } from './quick'
import { Dot, Icon } from './ui'

export type Item = 'line' | { label: string; color?: number; checked?: boolean; danger?: boolean; items?: Item[]; run?: () => void }
/** What the traffic page shows first. */
export type Filter = { query?: string; only?: string }
export type MenuState = { x: number; y: number; from: HTMLElement; title: string; items: Item[] }

/** What the pages can open: the menus of a right click, and the forms. */
export type Actions = {
  app: (e: MouseEvent, seen: Seen) => void
  site: (e: MouseEvent, seen: Seen & { host: string }) => void
  exit: (e: MouseEvent, exit: Known) => void
  rule: (e: MouseEvent, rule: Rule) => void
  sub: (e: MouseEvent, sub: Subscription) => void
  updateSub: (sub: Subscription) => Promise<void>
  editRule: (rule?: Rule) => void
  addPacks: () => void
  editExit: (exit?: Exit) => void
  removeExit: (exit: Exit) => void
}
export const ActionsContext = createContext<Actions>(null!)
export const useActions = () => useContext(ActionsContext)

const rtl = () => document.documentElement.dir === 'rtl'
const edge = 8

/** The place for a menu: at the pointer, or under the button that opened it. */
export function placeOf(e: MouseEvent) {
  const from = e.currentTarget as HTMLElement
  if (e.type === 'contextmenu') return { x: e.clientX, y: e.clientY, from }
  const box = from.getBoundingClientRect()
  return { x: rtl() ? box.right : box.left, y: box.bottom + 4, from }
}

/** The button for people who do not use the right click. */
export const menuButton = (open: (e: MouseEvent) => void) => ({ 'aria-haspopup': 'menu' as const, onClick: open, onContextMenu: open })

type Side = { start: number; end: number; y: number } // a menu opens from `end`, or from `start` when there is no room

function List({ title, items, side, close, back }: { title: string; items: Item[]; side: Side; close: (focus?: boolean) => void; back?: () => void }) {
  const box = useRef<HTMLDivElement>(null)
  const timer = useRef(0)
  const [sub, setSub] = useState<{ index: number; side: Side }>()
  const [style, setStyle] = useState<React.CSSProperties>({ visibility: 'hidden' })

  useLayoutEffect(() => {
    const { offsetWidth: w, offsetHeight: h } = box.current!
    const left = rtl() ? side.end - w : side.end
    const other = rtl() ? side.start : side.start - w
    const fits = left >= edge && left + w <= innerWidth - edge
    setStyle({ left: Math.max(edge, Math.min(fits ? left : other, innerWidth - w - edge)), top: Math.max(edge, Math.min(side.y, innerHeight - h - edge)) })
  }, [side.start, side.end, side.y, items.length])
  useEffect(() => { if (style.visibility !== 'hidden') (back ? buttons()[0] : box.current)?.focus({ preventScroll: true }) }, [style.visibility])
  useEffect(() => () => clearTimeout(timer.current), [])

  const marks = items.some((item) => item !== 'line' && item.checked !== undefined)
  const buttons = () => [...box.current!.querySelectorAll<HTMLButtonElement>('.menu-item')]
  const openSub = (index: number, button: HTMLElement) => {
    const r = button.getBoundingClientRect()
    setSub({ index, side: { start: rtl() ? r.right : r.left, end: rtl() ? r.left : r.right, y: r.top - 6 } })
  }
  const keys = (e: KeyboardEvent) => {
    const all = buttons(), at = all.indexOf(document.activeElement as HTMLButtonElement)
    const next = { ArrowDown: at + 1, ArrowUp: at < 0 ? all.length - 1 : at - 1 + all.length, Home: 0, End: all.length - 1 }[e.key]
    if (next !== undefined) all[next % all.length].focus()
    else if (e.key === (rtl() ? 'ArrowLeft' : 'ArrowRight')) { if (all[at]?.getAttribute('aria-haspopup')) all[at].click() }
    else if (e.key === (rtl() ? 'ArrowRight' : 'ArrowLeft')) back?.()
    else if (e.key === 'Escape' || e.key === 'Tab') close(true)
    else return
    e.preventDefault()
    e.stopPropagation()
  }
  return (
    <>
      <div ref={box} className="menu" role="menu" aria-label={title} tabIndex={-1} style={style} onKeyDown={keys}>
        {!back && <div className="menu-title cut" dir="auto" title={title}>{title}</div>}
        {items.map((item, i) => item === 'line' ? <div key={i} className="menu-line" role="separator" /> : (
          <button key={i} type="button" className={`menu-item${item.danger ? ' is-danger' : ''}${sub?.index === i ? ' is-open' : ''}`} tabIndex={-1}
            role={item.checked === undefined ? 'menuitem' : 'menuitemradio'} aria-checked={item.checked} aria-haspopup={item.items && 'menu'} aria-expanded={item.items && sub?.index === i}
            onPointerEnter={(e) => { // a short wait, so that the pointer can cross other rows on its way to the submenu
              const button = e.currentTarget
              clearTimeout(timer.current)
              timer.current = window.setTimeout(() => { button.focus({ preventScroll: true }); if (item.items) openSub(i, button); else setSub(undefined) }, sub ? 160 : 40)
            }}
            onClick={(e) => { clearTimeout(timer.current); if (item.items) openSub(i, e.currentTarget); else { close(true); item.run?.() } }}>
            {marks && <span className="menu-mark">{item.checked && <Icon name="check" small />}</span>}
            {item.color !== undefined && <Dot color={item.color} />}
            <span className="cut" dir="auto">{item.label}</span>
            {item.items && <Icon name="chevSide" small />}
          </button>
        ))}
      </div>
      {sub && <div onPointerEnter={() => clearTimeout(timer.current)} style={{ display: 'contents' }}>
        <List key={sub.index} title={(items[sub.index] as { label: string }).label} items={(items[sub.index] as { items: Item[] }).items} side={sub.side} close={close}
          back={() => { buttons()[items.slice(0, sub.index).filter((x) => x !== 'line').length]?.focus(); setSub(undefined) }} />
      </div>}
    </>
  )
}

export function Menu({ menu, onClose }: { menu: MenuState; onClose: () => void }) {
  const close = (focus?: boolean) => { onClose(); if (focus) menu.from.focus({ preventScroll: true }) }
  useEffect(() => {
    window.addEventListener('blur', onClose)
    window.addEventListener('resize', onClose)
    return () => { window.removeEventListener('blur', onClose); window.removeEventListener('resize', onClose) }
  }, [])
  return (
    <div className="menu-layer" onPointerDown={(e) => { if (e.target === e.currentTarget) onClose() }} onContextMenu={(e) => { e.preventDefault(); if (e.target === e.currentTarget) onClose() }}>
      <List title={menu.title} items={menu.items} side={{ start: menu.x, end: menu.x, y: menu.y }} close={close} />
    </div>
  )
}
