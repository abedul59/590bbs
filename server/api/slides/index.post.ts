import { assertAdminPassword } from '../../utils/adminPassword'
import { normalizeSlides, presentationWriter } from '../../utils/presentationStore'
import { newSlide } from '../../../utils/localPresentation'

export default defineEventHandler(async (event) => {
  assertAdminPassword(event)
  const body = await readBody<{ title?: string }>(event)
  const title = String(body?.title || '').trim().slice(0, 180)
  if (!title) throw createError({ statusCode: 400, message: '簡報標題不能為空。' })
  const id = crypto.randomUUID()
  const client = presentationWriter(event)
  const { error } = await client.from('local_presentations').insert({ id, title, slides: normalizeSlides([newSlide()]) })
  if (error) throw createError({ statusCode: 502, message: '建立站內簡報失敗，請確認已建立資料表。' })
  return { id, editUrl: new URL(`/slides/${id}`, getRequestURL(event)).href }
})
