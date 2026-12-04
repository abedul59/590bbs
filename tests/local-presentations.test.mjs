import assert from 'node:assert/strict'
import test from 'node:test'
import { newPresentationLink, newSlide, getPresentationLink, keepPresentationLink, PRESENTATION_MARKER } from '../utils/localPresentation.ts'
import { getVisibleBulletinLinks, isBulletinHidden, setBulletinHidden } from '../utils/bulletinVisibility.ts'
import { themes, transitions, getTheme, getThemeStyle } from '../utils/presentationDesign.ts'
import { safePresentationFilename } from '../utils/presentationFilename.ts'

test('a new presentation starts with one slide and stays out of visible bulletin links', () => {
  const id = crypto.randomUUID()
  const deck = newPresentationLink(id)
  assert.equal(deck.url, id)
  assert.equal(newSlide().elements.length, 0)
  assert.equal('slides' in deck, false)
  assert.deepEqual(getVisibleBulletinLinks({ links: [deck, { name: '講義', url: 'https://example.com' }] }), [{ name: '講義', url: 'https://example.com' }])
})

test('editing links or hiding a bulletin preserves its presentation', () => {
  const deck = newPresentationLink(crypto.randomUUID())
  const source = { links: [deck, { name: '舊網址', url: 'https://example.com/old' }] }
  const edited = keepPresentationLink(source.links, [{ name: '新網址', url: 'https://example.com/new' }])
  assert.equal(getPresentationLink(edited)?.url, deck.url)
  const hidden = setBulletinHidden({ links: edited }, true)
  assert.equal(isBulletinHidden({ links: hidden }), true)
  assert.equal(hidden.filter(link => link.name === PRESENTATION_MARKER).length, 1)
  assert.equal(getPresentationLink(setBulletinHidden({ links: hidden }, false))?.url, deck.url)
})

test('all theme and transition choices have unique stored identifiers', () => {
  assert.equal(themes.length, 100)
  assert.equal(new Set(themes.map(theme => theme.id)).size, 100)
  assert.equal(themes.filter(theme => ['editorial', 'grid', 'arc', 'frame', 'diagonal'].includes(theme.variant)).length, 50)
  assert.equal(transitions.length, 20)
  assert.equal(new Set(transitions.map(([id]) => id)).size, 20)
  assert.equal(getTheme('forest-band').name, '森林・色帶')
  assert.match(getThemeStyle('forest-band').backgroundImage, /linear-gradient/)
  assert.equal(getTheme('unknown').id, 'classic-plain')
  assert.match(getThemeStyle('boardroom-grid').backgroundImage, /linear-gradient/)
})

test('export filenames keep the title without unsafe filesystem characters', () => {
  assert.equal(safePresentationFilename('  學期/成果:簡報  '), '學期_成果_簡報')
  assert.equal(safePresentationFilename('   '), '簡報')
})
