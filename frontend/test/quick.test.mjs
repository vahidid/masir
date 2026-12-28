import assert from 'node:assert/strict'
import test from 'node:test'
import { join, place, send, store } from '../src/quick.ts'

const chrome = { name: 'Google Chrome', path: '/Applications/Google Chrome.app' }
const mail = { name: 'Mail', path: '/Applications/Mail.app' }
const rule = (id, apps, sites, exit, more) => ({ id, on: true, apps, sites, exit, ...more })
const seen = (host, more) => ({ host, path: chrome.path, app: chrome.name, ...more })
const ids = (rules) => rules.map((r) => r.id || 'new').join()

test('a site rule goes above the app rule that catches it, and below narrower ones', () => {
  const rules = [rule('maps', [], ['maps.google.com'], 'a'), rule('chrome', [chrome], [], 'b'), rule('mail', [mail], [], 'c')]
  assert.equal(ids(send(rules, { site: 'google.com' }, 'x', seen('www.google.com', { rule: 'chrome' }))), 'maps,new,chrome,mail')
})
test('the ready lists of a rule count as its sites', () => {
  const rules = [rule('list', [], [], 'b', { lists: ['ai'] })], covers = () => ['a.com']
  assert.equal(ids(send(rules, { site: 'www.a.com' }, 'x', seen('www.a.com', { covers }))), 'new,list')
  assert.deepEqual(join(rules, 'list', { site: 'b.com' }, seen('b.com', { covers }))[0], { ...rules[0], sites: ['b.com'] })
})
test('nothing catches it: the new rule is last', () => {
  assert.equal(ids(send([rule('mail', [mail], [], 'c')], { site: 'a.com' }, 'x', seen('a.com', { rule: '' }))), 'mail,new')
})
test('its own rule changes instead of a second one, also when it is off', () => {
  const next = send([rule('chrome', [chrome], [], 'b'), rule('own', [], ['a.com'], 'c', { on: false })], { site: 'a.com' }, 'x', seen('a.com'))
  assert.equal(ids(next), 'own,chrome')
  assert.deepEqual([next[0].exit, next[0].on], ['x', true])
})
test('an app rule stays below site rules', () => {
  assert.equal(ids(send([rule('site', [], ['a.com'], 'b')], { app: chrome }, 'x', { path: chrome.path, app: chrome.name })), 'site,new')
})
test('a rule for a site in one app does not count for other apps', () => {
  assert.equal(ids(send([rule('both', [mail], ['a.com'], 'b', { both: true })], { site: 'a.com' }, 'x', seen('a.com'))), 'both,new')
})
test('an address range is known from the service', () => {
  assert.equal(ids(send([rule('net', [], ['10.0.0.0/8'], 'b')], { site: '10.1.1.1' }, 'x', seen('10.1.1.1', { rule: 'net' }))), 'new,net')
})
test('Safari has two paths', () => {
  const safari = { name: 'Safari', path: '/Applications/Safari.app' }
  const other = '/System/Cryptexes/App/System/Applications/Safari.app'
  assert.equal(ids(send([rule('s', [safari], [], 'b')], { app: { name: 'Safari', path: other } }, 'x', { path: other, app: 'Safari' })), 's')
})
test('joining a lower rule moves the site there and keeps the order', () => {
  const next = join([rule('one', [], ['a.com', 'b.com'], 'x'), rule('two', [mail], [], 'y')], 'two', { site: 'a.com' }, seen('a.com', { rule: 'one' }))
  assert.deepEqual(next.map((r) => [r.id, r.sites]), [['one', ['b.com']], ['two', ['a.com']]])
})
test('joining a rule below an app rule lifts it', () => {
  assert.equal(ids(join([rule('chrome', [chrome], [], 'x'), rule('two', [], ['b.com'], 'y')], 'two', { site: 'a.com' }, seen('a.com', { rule: 'chrome' }))), 'two,chrome')
})
test('a rule that would not catch the traffic stays where it is', () => {
  const rules = [rule('chrome', [chrome], [], 'x'), rule('both', [mail], ['b.com'], 'y', { both: true })]
  assert.equal(ids(place(rules, rules[1], seen('b.com'))), 'chrome,both')
})
test('store reaches the new list and undo restores the old one', async () => {
  let rules = [rule('1', [chrome], [], 'a'), rule('2', [], ['a.com'], 'b')], n = 2
  const service = async (method, path, body) => {
    const id = path.split('/')[3]
    if (method === 'DELETE') rules = rules.filter((r) => r.id !== id)
    else if (method === 'POST') rules = [...rules, { ...body, id: String(++n) }]
    else if (id) rules = rules.map((r) => (r.id === id ? body : r))
    else rules = body.map((x) => rules.find((r) => r.id === x))
    return { rules }
  }
  const old = rules
  await store(service, rules, send(rules, { site: 'c.com' }, 'x', seen('c.com')))
  assert.equal(ids(rules), '3,1,2')
  await store(service, rules, old)
  assert.deepEqual(rules, old)
  await store(service, rules, rules.slice(1))
  await store(service, rules, old)
  assert.deepEqual(rules.map((r) => r.apps.length), [1, 0])
})
