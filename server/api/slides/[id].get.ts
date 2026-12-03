import { findPresentation, normalizeSlides, requirePresentationId } from '../../utils/presentationStore'

export default defineEventHandler(async (event) => {
  const id = requirePresentationId(getRouterParam(event, 'id'))
  const presentation = await findPresentation(event, id)
  return { title: presentation.title, slides: normalizeSlides(presentation.slides) }
})
