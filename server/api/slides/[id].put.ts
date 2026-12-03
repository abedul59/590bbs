import { assertAdminPassword } from '../../utils/adminPassword'
import { normalizeSlides, presentationWriter, requirePresentationId } from '../../utils/presentationStore'

export default defineEventHandler(async (event) => {
  assertAdminPassword(event)
  const id = requirePresentationId(getRouterParam(event, 'id'))
  const body = await readBody<{ slides?: unknown }>(event)
  const slides = normalizeSlides(body?.slides)
  const client = presentationWriter(event)
  const { error } = await client.from('local_presentations').update({ slides, updated_at: new Date().toISOString() }).eq('id', id)
  if (error) throw createError({ statusCode: 502, message: '儲存簡報失敗。' })
  return { saved: true }
})
