import assert from 'node:assert/strict'
import test from 'node:test'
import { applyListToText, continueListOnEnter } from '../utils/presentationLists.ts'

test('bullet and numbered lists can be applied and removed from selected lines', () => {
  const source = '標題\n蘋果\n香蕉\n結尾'
  const bullets = applyListToText(source, 3, 8, 'bullet')
  assert.equal(bullets.text, '標題\n• 蘋果\n• 香蕉\n結尾')
  assert.equal(applyListToText(bullets.text, 3, 12, 'bullet').text, source)
  assert.equal(applyListToText(source, 3, 8, 'number').text, '標題\n1. 蘋果\n2. 香蕉\n結尾')
})

test('enter continues a list and an empty item ends it', () => {
  assert.deepEqual(continueListOnEnter('• 蘋果', 4), { text: '• 蘋果\n• ', caret: 7 })
  assert.deepEqual(continueListOnEnter('2. 香蕉', 5), { text: '2. 香蕉\n3. ', caret: 9 })
  assert.deepEqual(continueListOnEnter('• ', 2), { text: '', caret: 0 })
  assert.equal(continueListOnEnter('一般文字', 4), null)
})
