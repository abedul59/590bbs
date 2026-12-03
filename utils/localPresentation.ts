export const PRESENTATION_MARKER = '__590bbs_presentation__'

export type SlideElement = {
  id: string
  type: 'text' | 'image'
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
}

export type Slide = { id: string; background: string; elements: SlideElement[] }
export type PresentationLink = { name: string; url: string }

export const newSlide = (): Slide => ({
  id: crypto.randomUUID(),
  background: '#ffffff',
  elements: []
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
