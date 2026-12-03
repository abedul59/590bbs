import { assertAdminPassword } from '../../utils/adminPassword'
import { presentationWriter, requirePresentationId } from '../../utils/presentationStore'

export default defineEventHandler(async (event) => {
  assertAdminPassword(event)
  const id = requirePresentationId(getRouterParam(event, 'id'))
  const client = presentationWriter(event)
  const { error } = await client.from('local_presentations').delete().eq('id', id)
  if (error) throw createError({ statusCode: 502, message: '刪除站內簡報失敗。' })
  return { deleted: true }
})
