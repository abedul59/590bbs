import assert from 'node:assert/strict'
import test from 'node:test'
import { isGooglePresentationUrl } from '../utils/googlePresentation.ts'

const id = '1AbCdEfGhIjKlMnOp_-qrs'

test('accepts Google Slides edit, share, account and published links', () => {
  for (const path of [`d/${id}/edit?usp=sharing#slide=id.p`, `d/${id}`, `u/0/d/${id}/edit`, `d/e/${id}/pub?start=false`]) {
    assert.equal(isGooglePresentationUrl(`https://docs.google.com/presentation/${path}`), true, path)
  }
  assert.equal(isGooglePresentationUrl(`https://docs.google.com/a/school.edu.tw/presentation/d/${id}/edit`), true)
})

test('rejects other documents, lookalike hosts and links without a presentation', () => {
  for (const url of ['', null, 'slides', 'https://slides.new', 'https://docs.google.com/presentation/u/0/', `https://docs.google.com/document/d/${id}/edit`, `https://docs.google.com.evil.test/presentation/d/${id}/edit`, `http://docs.google.com/presentation/d/${id}/edit`]) {
    assert.equal(isGooglePresentationUrl(url), false, String(url))
  }
})
