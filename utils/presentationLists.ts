export type ListKind = 'bullet' | 'number'

const BULLET = /^•\s?/
const NUMBER = /^\d+[.)]\s?/
const ANY_PREFIX = /^(?:•\s?|\d+[.)]\s?)/

export const applyListToText = (text: string, start: number, end: number, kind: ListKind) => {
  const first = start <= 0 ? 0 : text.lastIndexOf('\n', start - 1) + 1
  const lastIndex = end > start && text[end - 1] === '\n' ? end - 1 : end
  const lastBreak = text.indexOf('\n', lastIndex)
  const last = lastBreak < 0 ? text.length : lastBreak
  const lines = text.slice(first, last).split('\n')
  const matches = kind === 'bullet' ? BULLET : NUMBER
  const remove = lines.every(line => matches.test(line))
  const updated = lines.map((line, index) => {
    const body = line.replace(ANY_PREFIX, '')
    return remove ? body : `${kind === 'bullet' ? '•' : `${index + 1}.`} ${body}`
  }).join('\n')
  const result = text.slice(0, first) + updated + text.slice(last)
  return { text: result, caret: first + updated.length }
}

export const continueListOnEnter = (text: string, caret: number) => {
  const lineStart = caret <= 0 ? 0 : text.lastIndexOf('\n', caret - 1) + 1
  const beforeCaret = text.slice(lineStart, caret)
  const match = beforeCaret.match(ANY_PREFIX)
  if (!match) return null
  const prefix = match[0]
  if (!beforeCaret.slice(prefix.length).trim() && (caret === text.length || text[caret] === '\n')) {
    return { text: text.slice(0, lineStart) + text.slice(lineStart + prefix.length), caret: lineStart }
  }
  const nextPrefix = prefix.startsWith('•') ? '• ' : `${Number.parseInt(prefix, 10) + 1}. `
  const insert = `\n${nextPrefix}`
  return { text: text.slice(0, caret) + insert + text.slice(caret), caret: caret + insert.length }
}
