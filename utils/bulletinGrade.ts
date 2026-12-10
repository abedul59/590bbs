import { BULLETIN_GRADE_MARKER } from './bulletinVisibility'

type BulletinLink = { name?: string; url?: string }

export const isGradeCategory = (category: string | null | undefined) =>
  ['英語', '國際文化', '資訊', '資訊科技'].includes(category || '')

export const getBulletinGrade = (links: BulletinLink[] | null | undefined): string => {
  const grade = Array.isArray(links) ? links.find(link => link?.name === BULLETIN_GRADE_MARKER)?.url : ''
  return ['7', '8', '9'].includes(grade || '') ? grade! : ''
}

export const setBulletinGrade = (links: BulletinLink[] | null | undefined, grade: string): BulletinLink[] => {
  const withoutGrade = Array.isArray(links) ? links.filter(link => link?.name !== BULLETIN_GRADE_MARKER) : []
  return ['7', '8', '9'].includes(grade) ? [...withoutGrade, { name: BULLETIN_GRADE_MARKER, url: grade }] : withoutGrade
}
