/**
 * The picture between the apps and the exits. Every stream runs through the
 * junction in the middle. Its width is the speed. Pulses run to the exit for
 * uploads and to the app for downloads.
 */
export type Line = {
  id: string
  /** Heights of the app and the exit. Without `from` the line starts at the junction, without `to` it ends there. */
  from?: number; to?: number
  mid: number // the height in the junction, from its centre
  color: string // #rrggbb
  kind: 'stream' | 'ready' | 'wait' | 'rest'
  width: number; up: number; down: number
  dim: boolean
  delay: number // ms, so that exits that connect together light up one after the other
}
export type Look = { quiet: string; head: string; dark: boolean }

/** A line as it is drawn now. It moves to its goal little by little. */
type Drawn = Pick<Line, 'from' | 'to' | 'mid' | 'width'> & { goal: Line; alpha: number; grown: number; born: number; runUp: number; runDown: number; pulses: number[]; gone: boolean }

const slots = 5
const hole = 34 // half of the junction: lines hide behind it
const smooth = (u: number) => u * u * (3 - 2 * u)
const toward = (a: number, b: number, rate: number) => (Math.abs(b - a) < 0.004 ? b : a + (b - a) * rate)
/** The colour between two colours of the form #rrggbb. */
const mix = (a: string, b: string) => '#' + [1, 3, 5].map((i) => ((parseInt(a.slice(i, i + 2), 16) + parseInt(b.slice(i, i + 2), 16)) >> 1).toString(16).padStart(2, '0')).join('')
/** 0 for a sleeping stream, 1 for one of 10 MB/s and more. */
const strength = (bytes: number) => (bytes < 20 ? 0 : Math.min(1, Math.log10(bytes / 20) / 5.7))

export class Picture {
  private lines = new Map<string, Drawn>()
  private look: Look = { quiet: '#888', head: '#fff', dark: true }
  private frame = 0
  private last = 0
  private size = { w: 0, h: 0 }
  private still = matchMedia('(prefers-reduced-motion: reduce)')

  constructor(private canvas: HTMLCanvasElement, private rtl: () => boolean) {}

  resize(w: number, h: number) {
    const scale = devicePixelRatio || 1
    this.size = { w, h }
    this.canvas.width = Math.round(w * scale)
    this.canvas.height = Math.round(h * scale)
    this.wake()
  }

  show(lines: Line[], look: Look) {
    this.look = look
    const now = performance.now()
    const seen = new Set<string>()
    for (const goal of lines) {
      seen.add(goal.id)
      const old = this.lines.get(goal.id)
      if (!old) {
        const { from, to, mid, width } = goal
        this.lines.set(goal.id, { goal, from, to, mid, width, alpha: 0, grown: 0, born: now + goal.delay, runUp: 0, runDown: 0.4, pulses: Array(slots * 2).fill(0), gone: false })
        continue
      }
      if (old.goal.kind !== goal.kind && goal.kind === 'ready') { old.grown = 0; old.born = now + goal.delay }
      old.goal = goal
      old.gone = false
    }
    for (const [id, line] of this.lines) if (!seen.has(id)) line.gone = true
    this.wake()
  }

  stop() { cancelAnimationFrame(this.frame); this.frame = 0 }

  private wake() {
    if (this.frame) return
    this.last = 0
    this.frame = requestAnimationFrame(this.step)
  }

  // 30 pictures a second are enough and spare the processor.
  private step = (now: number) => {
    this.frame = requestAnimationFrame(this.step)
    if (this.last && now - this.last < 30) return
    const dt = this.last ? Math.min(100, now - this.last) / 1000 : 0.033
    this.last = now
    if (!this.draw(now, this.still.matches ? 100 : dt)) this.stop()
  }

  /** Draws one picture. The answer tells whether the next one would look different. */
  private draw(now: number, dt: number): boolean {
    const { w, h } = this.size
    const g = this.canvas.getContext('2d')
    if (!g || !w) return false
    const scale = this.canvas.width / w
    g.setTransform(this.rtl() ? -scale : scale, 0, 0, scale, this.rtl() ? this.canvas.width : 0, 0)
    g.clearRect(0, 0, w, h)
    g.lineCap = 'round'
    g.lineJoin = 'round'
    const c = w / 2, rate = Math.min(1, dt * 7)
    let moving = false
    for (const [id, line] of this.lines) {
      const { goal } = line
      const before = [line.alpha, line.grown, line.mid, line.width, line.from, line.to].join()
      line.alpha = toward(line.alpha, line.gone ? 0 : goal.dim ? 0.14 : 1, rate)
      if (now >= line.born || dt > 1) line.grown = Math.min(1, line.grown + dt / 0.55)
      else moving = true
      line.mid = toward(line.mid, goal.mid, rate)
      line.width = toward(line.width, goal.width, rate)
      if (line.from !== undefined) line.from = toward(line.from, goal.from ?? line.from, rate)
      if (line.to !== undefined) line.to = toward(line.to, goal.to ?? line.to, rate)
      if (line.gone && line.alpha === 0) { this.lines.delete(id); continue }
      if (before !== [line.alpha, line.grown, line.mid, line.width, line.from, line.to].join()) moving = true

      const start = line.from === undefined ? c : 0, end = line.to === undefined ? c : w
      const y = (x: number) => {
        const mid = h / 2 + line.mid
        if (x < c - hole) return line.from === undefined ? mid : line.from + (mid - line.from) * smooth(x / (c - hole))
        if (x > c + hole) return line.to === undefined ? mid : mid + (line.to - mid) * smooth((x - c - hole) / (w - c - hole))
        return mid
      }
      const trace = (a: number, b: number) => {
        g.beginPath()
        const n = Math.max(2, Math.ceil(Math.abs(b - a) / 7))
        for (let i = 0; i <= n; i++) { const x = a + ((b - a) * i) / n; g.lineTo(x, y(x)) }
        g.stroke()
      }

      const { quiet, dark } = this.look
      if (goal.kind === 'wait' || goal.kind === 'rest') {
        g.strokeStyle = quiet
        g.lineWidth = 1.5
        g.globalAlpha = line.alpha * (goal.kind === 'wait' ? 0.75 : 0.45)
        g.setLineDash(goal.kind === 'wait' ? [1, 6] : [])
        trace(start, end)
        g.setLineDash([])
        if (goal.kind === 'wait' && !this.still.matches) { // a call that goes out again and again until the exit answers
          moving = true
          line.runUp = (line.runUp + dt * 0.75) % 1.25
          this.pulse(g, y, start + hole, end, line.runUp, 1, 26, goal.color, 2.2, line.alpha * Math.max(0, Math.sin(Math.min(1, line.runUp) * Math.PI)))
        }
        continue
      }

      const reach = start + (end - start) * smooth(line.grown)
      if (goal.kind === 'ready') { // the quiet line stays under the colour while it grows
        g.strokeStyle = quiet
        g.lineWidth = 1.5
        g.globalAlpha = line.alpha * 0.45 * (1 - line.grown)
        trace(start, end)
      }
      let paint: string | CanvasGradient = goal.color
      if (line.from !== undefined) { // it comes out of the app softly
        paint = g.createLinearGradient(0, 0, c, 0)
        paint.addColorStop(0, `${goal.color}00`)
        paint.addColorStop(0.3, mix(goal.color, quiet))
        paint.addColorStop(1, goal.color)
      }
      g.strokeStyle = paint
      g.lineWidth = line.width
      g.globalAlpha = line.alpha * (goal.kind === 'ready' ? 0.5 : line.width < 3 ? 0.6 : dark ? 0.36 : 0.3)
      trace(start, reach)
      if (goal.kind !== 'stream') continue
      if (this.still.matches || line.grown < 1) continue

      const lane = line.width > 4 ? line.width / 4 : 0 // both directions have a side of their own
      for (const way of [1, -1] as const) {
        const power = strength(way === 1 ? goal.up : goal.down)
        const count = power === 0 ? 0 : 1 + Math.round(power * (slots - 1))
        const speed = (70 + 210 * power) / w
        if (way === 1) line.runUp = (line.runUp + speed * dt) % 1
        else line.runDown = (line.runDown + speed * dt) % 1
        for (let i = 0; i < slots; i++) {
          const slot = way === 1 ? i : slots + i
          line.pulses[slot] = toward(line.pulses[slot], i < count ? 1 : 0, rate)
          if (line.pulses[slot] === 0) continue
          moving = true
          const run = ((way === 1 ? line.runUp : line.runDown) + ((i * 0.618) % 1)) % 1
          const place = way === 1 ? run : 1 - run
          const edge = Math.min(1, place * 5, (1 - place) * 12) // soft at the app, like its stream
          this.pulse(g, (x) => y(x) + way * lane, start, end, place, way, 24 + 40 * power, goal.color, Math.max(1.6, Math.min(3.2, line.width / 3)), line.alpha * line.pulses[slot] * edge)
        }
      }
    }
    g.globalAlpha = 1
    return moving
  }

  /** A short light with a tail that fades out. */
  private pulse(g: CanvasRenderingContext2D, y: (x: number) => number, start: number, end: number, at: number, way: 1 | -1, tail: number, color: string, width: number, alpha: number) {
    if (alpha <= 0.01) return
    const head = start + (end - start) * Math.min(1, at), back = Math.max(start, Math.min(end, head - way * tail))
    if (Math.abs(head - back) < 1) return
    const light = g.createLinearGradient(head - way * tail, 0, head, 0)
    light.addColorStop(0, `${color}00`)
    light.addColorStop(0.75, color)
    light.addColorStop(1, this.look.dark ? this.look.head : color)
    g.strokeStyle = light
    g.lineWidth = width
    g.globalAlpha = alpha
    g.beginPath()
    for (let i = 0; i <= 8; i++) { const x = back + ((head - back) * i) / 8; g.lineTo(x, y(x)) }
    g.stroke()
  }
}
