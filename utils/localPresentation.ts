export const PRESENTATION_MARKER = '__590bbs_presentation__'

export type SlideElement = {
  id: string
  type: 'text' | 'image' | 'shape'
  x: number
  y: number
  w: number
  h: number
  text?: string
  src?: string
  fontSize?: number
  color?: string
  bold?: boolean
  align?: 'left' | 'center' | 'right'
  italic?: boolean
  underline?: boolean
  fontFamily?: string
  shape?: 'rectangle' | 'ellipse' | 'triangle' | 'line'
  fill?: string
  rotation?: number
}

export type Slide = { id: string; background: string; elements: SlideElement[]; themeId?: string; transition?: string; notes?: string }
export type PresentationLink = { name: string; url: string }

export const newSlide = (): Slide => ({
  id: crypto.randomUUID(),
  background: '#ffffff',
  elements: [],
  themeId: 'classic-plain',
  transition: 'none',
  notes: ''
})

export const newPresentationLink = (id: string): PresentationLink => ({
  name: PRESENTATION_MARKER,
  url: id
})

export const getPresentationLink = (links: unknown, id?: string): PresentationLink | null => {
  if (!Array.isArray(links)) return null
  const link = links.find(item => item?.name === PRESENTATION_MARKER && typeof item.url === 'string' && (!id || item.url === id))
  return link ? link as PresentationLink : null
}

export const keepPresentationLink = (sourceLinks: unknown, visibleLinks: unknown) => {
  const presentation = getPresentationLink(sourceLinks)
  return [...(Array.isArray(visibleLinks) ? visibleLinks : []), ...(presentation ? [presentation] : [])]
}
