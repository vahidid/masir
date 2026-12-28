import assert from 'node:assert/strict'
import test from 'node:test'
import { exitsToShow, maxApps, progress, smoothen, streamsOf } from '../src/flow.ts'

const conn = (appPath, exit, up, down) => ({ appPath, exit, up, down })
const exit = (id, status = 'connected', on = true) => ({ id, status, exit: { on } })

test('connections of one app through one exit are one stream', () => {
  const speeds = smoothen(new Map(), [conn('/a', 'x', 10, 0), conn('/a', 'x', 0, 20), conn('/a', 'y', 5, 5)])
  const { apps, streams } = streamsOf(speeds, new Map([['/a', 'A']]), 'others')
  assert.deepEqual(apps.map((a) => a.name), ['A'])
  assert.deepEqual(streams.map((s) => [s.exit, s.up, s.down]), [['x', 4, 8], ['y', 2, 2]])
})

test('a stream fades out after its connections close', () => {
  let speeds = smoothen(new Map(), [conn('/a', 'x', 100, 0)])
  speeds = smoothen(speeds, [])
  assert.equal(speeds.get('/a\nx').up, 24)
  for (let i = 0; i < 10; i++) speeds = smoothen(speeds, [])
  assert.equal(speeds.size, 0)
})

test('the smallest apps and unknown traffic share the last row', () => {
  const conns = [conn('', 'x', 999, 0), ...Array.from({ length: maxApps }, (_, i) => conn(`/${i}`, 'x', 100 - i, 0))]
  const { apps, streams } = streamsOf(smoothen(new Map(), conns), new Map(), 'others')
  assert.equal(apps.length, maxApps)
  assert.deepEqual(apps.at(-1), { path: '', name: 'others', speed: (999 + 96) * 0.4 })
  assert.equal(streams.length, maxApps)
})

test('an app keeps its place when another one gets faster', () => {
  const speeds = smoothen(new Map(), [conn('/a', 'x', 10, 0), conn('/b', 'x', 90, 0), conn('/c', 'x', 50, 0)])
  assert.deepEqual(streamsOf(speeds, new Map(), 'others').apps.map((a) => a.path), ['/b', '/c', '/a'])
  assert.deepEqual(streamsOf(speeds, new Map(), 'others', ['/a', '/b']).apps.map((a) => a.path), ['/a', '/b', '/c'])
})

test('exits keep their order, and those with traffic or a fault stay when there is no room', () => {
  const all = [{ id: 'direct', status: 'connected' }, ...['a', 'b', 'c', 'd', 'e'].map((id) => exit(id)), exit('bad', 'error'), exit('last'), exit('off', 'off', false)]
  const { shown, more } = exitsToShow(all, new Set(['last']))
  assert.deepEqual(shown.map((e) => e.id), ['direct', 'a', 'b', 'bad', 'last'])
  assert.equal(more, 3)
  assert.equal(exitsToShow(all.slice(0, 4), new Set()).more, 0)
})

test('Masir is up when no exit is on its way any more', () => {
  const live = (running, ...status) => ({ running, exits: Object.fromEntries(status.map((s, i) => [i, { status: s }])) })
  assert.deepEqual(progress(['0', '1'], undefined), { ready: 0, waiting: true })
  assert.deepEqual(progress(['0', '1'], live(false, 'connected', 'connected')), { ready: 0, waiting: true })
  assert.deepEqual(progress(['0', '1'], live(true, 'connected', 'connecting')), { ready: 1, waiting: true })
  assert.deepEqual(progress(['0', '1'], live(true, 'connected', 'error')), { ready: 1, waiting: false })
  assert.deepEqual(progress([], live(true)), { ready: 0, waiting: false })
})
