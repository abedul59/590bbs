import { serverSupabaseClient, serverSupabaseServiceRole } from '#supabase/server'
import { PRESENTATION_MARKER, type Slide } from '../../utils/localPresentation'
import { themes, transitions } from '../../utils/presentationDesign'

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i
const COLOR = /^#[0-9a-f]{6}$/i
const IMAGE = /^data:image\/(?:png|jpeg|webp);base64,[a-z0-9+/=]+$/i

export const requirePresentationId = (value: string | undefined) => {
  if (!value || !UUID.test(value)) throw createError({ statusCode: 400, message: '簡報網址無效。' })
  return value
}

export const findPresentation = async (event: Parameters<typeof serverSupabaseClient>[0], id: string) => {
  const client = await serverSupabaseClient(event)
  const { data, error } = await client.from('local_presentations')
    .select('id,title,slides')
    .eq('id', id)
    .maybeSingle()
  if (error) throw createError({ statusCode: 502, message: '讀取簡報失敗。' })
  if (!data) throw createError({ statusCode: 404, message: '找不到這份簡報。' })
  const { data: bulletin } = await client.from('bulletins').select('title')
    .contains('links', [{ name: PRESENTATION_MARKER, url: id }])
    .limit(1)
    .maybeSingle()
  return { ...data, title: bulletin?.title || data.title }
}

export const presentationWriter = (event: Parameters<typeof serverSupabaseServiceRole>[0]) => {
  const config = useRuntimeConfig(event)
  if (!config.supabase?.secretKey && !config.supabase?.serviceKey) {
    throw createError({ statusCode: 503, message: '站內簡報尚未設定 Supabase Secret Key。' })
  }
  return serverSupabaseServiceRole(event)
}

const bounded = (value: unknown, min: number, max: number, fallback: number) =>
  typeof value === 'number' && Number.isFinite(value) ? Math.max(min, Math.min(max, value)) : fallback

export const normalizeSlides = (value: unknown): Slide[] => {
  if (!Array.isArray(value) || value.length < 1 || value.length > 100 || Buffer.byteLength(JSON.stringify(value), 'utf8') > 2_500_000) {
    throw createError({ statusCode: 400, message: '簡報需有 1–100 張投影片，資料總量不可超過 2.5 MB。' })
  }
  return value.map((slide) => {
    if (!slide || typeof slide !== 'object' || !Array.isArray(slide.elements) || slide.elements.length > 40) {
      throw createError({ statusCode: 400, message: '投影片資料格式不正確。' })
    }
    return {
      id: requirePresentationId(slide.id),
      background: COLOR.test(slide.background) ? slide.background : '#ffffff',
      themeId: themes.some(theme => theme.id === slide.themeId) ? slide.themeId : 'classic-plain',
      transition: transitions.some(([key]) => key === slide.transition) ? slide.transition : 'none',
      notes: String(slide.notes || '').slice(0, 5000),
      elements: slide.elements.map((element: Record<string, unknown>) => {
        if (!element || !['text', 'image', 'shape'].includes(String(element.type))) {
          throw createError({ statusCode: 400, message: '投影片元素格式不正確。' })
        }
        const common = {
          id: requirePresentationId(element.id as string),
          type: element.type,
          x: bounded(element.x, 0, 95, 10),
          y: bounded(element.y, 0, 90, 10),
          w: bounded(element.w, 5, 100, 45),
          h: bounded(element.h, 5, 100, 20)
        }
        if (element.type === 'image') {
          if (typeof element.src !== 'string' || element.src.length > 1_500_000 || !IMAGE.test(element.src)) {
            throw createError({ statusCode: 400, message: '圖片須為 PNG、JPEG 或 WebP，且單張不可超過約 1 MB。' })
          }
          return { ...common, type: 'image' as const, src: element.src }
        }
        if (element.type === 'shape') {
          return {
            ...common,
            type: 'shape' as const,
            shape: ['rectangle', 'ellipse', 'triangle', 'line'].includes(String(element.shape)) ? element.shape : 'rectangle',
            fill: typeof element.fill === 'string' && COLOR.test(element.fill) ? element.fill : '#2563eb',
            rotation: bounded(element.rotation, -180, 180, 0)
          }
        }
        return {
          ...common,
          type: 'text' as const,
          text: String(element.text || '').slice(0, 5000),
          fontSize: bounded(element.fontSize, 12, 80, 32),
          color: typeof element.color === 'string' && COLOR.test(element.color) ? element.color : '#1f2937',
          bold: element.bold === true,
          align: element.align === 'center' || element.align === 'right' ? element.align : 'left',
          italic: element.italic === true,
          underline: element.underline === true,
          fontFamily: ['sans-serif', 'serif', 'monospace'].includes(String(element.fontFamily)) ? element.fontFamily : 'sans-serif'
        }
      })
    }
  })
}
