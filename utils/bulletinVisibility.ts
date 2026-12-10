export const BULLETIN_HIDDEN_MARKER = '__590bbs_hidden__'
export const BULLETIN_PRESENTATION_MARKER = '__590bbs_presentation__'
export const BULLETIN_GRADE_MARKER = '__590bbs_grade__'

type BulletinLink = { name?: string; url?: string }
type BulletinLike = { links?: BulletinLink[] | null }

export const isBulletinHidden = (bulletin: BulletinLike | null | undefined) =>
  Array.isArray(bulletin?.links) && bulletin.links.some(link => link?.name === BULLETIN_HIDDEN_MARKER)

export const getVisibleBulletinLinks = (bulletin: BulletinLike | BulletinLink[] | null | undefined) => {
  const links = Array.isArray(bulletin) ? bulletin : bulletin?.links
  return Array.isArray(links) ? links.filter(link => link?.name !== BULLETIN_HIDDEN_MARKER && link?.name !== BULLETIN_PRESENTATION_MARKER && link?.name !== BULLETIN_GRADE_MARKER) : []
}

export const setBulletinHidden = (bulletin: BulletinLike, hidden: boolean) => {
  const links = getVisibleBulletinLinks(bulletin)
  const presentation = Array.isArray(bulletin.links) ? bulletin.links.filter(link => link?.name === BULLETIN_PRESENTATION_MARKER) : []
  const grade = Array.isArray(bulletin.links) ? bulletin.links.filter(link => link?.name === BULLETIN_GRADE_MARKER) : []
  return hidden ? [...links, ...presentation, ...grade, { name: BULLETIN_HIDDEN_MARKER, url: '' }] : [...links, ...presentation, ...grade]
}
