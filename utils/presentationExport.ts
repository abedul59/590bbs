import { getTheme } from './presentationDesign'
import { safePresentationFilename } from './presentationFilename'
import type { Slide, SlideElement } from './localPresentation'

const WIDTH = 1600
const HEIGHT = 900
const SLIDE_W = 13.333
const SLIDE_H = 7.5

const drawTheme = (ctx: CanvasRenderingContext2D, slide: Slide) => {
  const theme = getTheme(slide.themeId)
  ctx.fillStyle = slide.background || theme.background
  ctx.fillRect(0, 0, WIDTH, HEIGHT)
  ctx.fillStyle = theme.accent
  const variant = theme.variant
  if (variant === 'band') ctx.fillRect(0, 0, 48, HEIGHT)
  if (variant === 'corner') {
    ctx.fillStyle = theme.soft
    ctx.beginPath(); ctx.moveTo(0, 0); ctx.lineTo(500, 0); ctx.lineTo(0, 350); ctx.closePath(); ctx.fill()
  }
  if (variant === 'split') {
    ctx.fillStyle = theme.soft
    ctx.beginPath(); ctx.moveTo(1100, 0); ctx.lineTo(WIDTH, 0); ctx.lineTo(WIDTH, HEIGHT); ctx.lineTo(1500, HEIGHT); ctx.closePath(); ctx.fill()
  }
  if (variant === 'halo') {
    const halo = ctx.createRadialGradient(1390, 150, 10, 1390, 150, 630)
    halo.addColorStop(0, theme.soft); halo.addColorStop(1, 'transparent')
    ctx.fillStyle = halo; ctx.fillRect(0, 0, WIDTH, HEIGHT)
  }
  if (variant === 'editorial') {
    ctx.fillStyle = theme.soft; ctx.fillRect(0, 0, WIDTH, 80)
    ctx.fillStyle = theme.accent; ctx.fillRect(0, 0, 20, HEIGHT)
  }
  if (variant === 'grid') {
    ctx.strokeStyle = theme.soft; ctx.lineWidth = 1
    for (let x = 0; x <= WIDTH; x += 40) { ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, HEIGHT); ctx.stroke() }
    for (let y = 0; y <= HEIGHT; y += 40) { ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(WIDTH, y); ctx.stroke() }
    ctx.fillStyle = theme.accent; ctx.fillRect(0, 0, 24, HEIGHT)
  }
  if (variant === 'arc') {
    ctx.strokeStyle = theme.soft; ctx.lineWidth = 120; ctx.beginPath(); ctx.arc(1650, 940, 570, 0, Math.PI * 2); ctx.stroke()
    ctx.strokeStyle = theme.accent; ctx.lineWidth = 16; ctx.beginPath(); ctx.arc(1650, 940, 375, 0, Math.PI * 2); ctx.stroke()
    ctx.fillStyle = theme.accent; ctx.fillRect(0, 0, 16, HEIGHT)
  }
  if (variant === 'frame') {
    ctx.strokeStyle = theme.accent; ctx.lineWidth = 18; ctx.strokeRect(12, 12, WIDTH - 24, HEIGHT - 24)
  }
  if (variant === 'diagonal') {
    ctx.fillStyle = theme.soft; ctx.beginPath(); ctx.moveTo(1200, 0); ctx.lineTo(WIDTH, 0); ctx.lineTo(WIDTH, HEIGHT); ctx.lineTo(1500, HEIGHT); ctx.closePath(); ctx.fill()
    ctx.strokeStyle = theme.accent; ctx.lineWidth = 42; ctx.beginPath(); ctx.moveTo(1200, 0); ctx.lineTo(1500, HEIGHT); ctx.stroke()
  }
}

const loadImage = (src: string) => new Promise<HTMLImageElement>((resolve, reject) => {
  const image = new Image()
  image.onload = () => resolve(image)
  image.onerror = () => reject(new Error('圖片讀取失敗，無法匯出。'))
  image.src = src
})

const drawShape = (ctx: CanvasRenderingContext2D, element: SlideElement, x: number, y: number, w: number, h: number) => {
  ctx.save()
  ctx.translate(x + w / 2, y + h / 2)
  ctx.rotate((element.rotation || 0) * Math.PI / 180)
  ctx.fillStyle = element.fill || '#2563eb'
  if (element.shape === 'ellipse') {
    ctx.beginPath(); ctx.ellipse(0, 0, w / 2, h / 2, 0, 0, Math.PI * 2); ctx.fill()
  } else if (element.shape === 'triangle') {
    ctx.beginPath(); ctx.moveTo(0, -h / 2); ctx.lineTo(w / 2, h / 2); ctx.lineTo(-w / 2, h / 2); ctx.closePath(); ctx.fill()
  } else if (element.shape === 'line') {
    ctx.fillRect(-w / 2, -h * .04, w, Math.max(3, h * .08))
  } else ctx.fillRect(-w / 2, -h / 2, w, h)
  ctx.restore()
}

const drawText = (ctx: CanvasRenderingContext2D, element: SlideElement, x: number, y: number, w: number, h: number) => {
  const size = Math.max(12, element.fontSize || 32) * WIDTH / 960
  const family = element.fontFamily === 'serif' ? 'serif' : element.fontFamily === 'monospace' ? 'monospace' : 'sans-serif'
  ctx.font = `${element.italic ? 'italic ' : ''}${element.bold ? 'bold ' : ''}${size}px ${family}`
  ctx.fillStyle = element.color || '#1f2937'
  ctx.textBaseline = 'top'
  ctx.textAlign = element.align || 'left'
  const lineHeight = size * 1.2
  const anchorX = element.align === 'center' ? x + w / 2 : element.align === 'right' ? x + w : x
  let lineY = y
  for (const paragraph of String(element.text || '').split('\n')) {
    let line = ''
    for (const character of paragraph) {
      if (line && ctx.measureText(line + character).width > w) {
        if (lineY + lineHeight > y + h) return
        ctx.fillText(line, anchorX, lineY)
        if (element.underline) { const tw = ctx.measureText(line).width; ctx.fillRect(anchorX - (element.align === 'center' ? tw / 2 : element.align === 'right' ? tw : 0), lineY + size, tw, Math.max(1, size / 20)) }
        lineY += lineHeight; line = character
      } else line += character
    }
    if (lineY + lineHeight > y + h) return
    ctx.fillText(line, anchorX, lineY)
    if (element.underline) { const tw = ctx.measureText(line).width; ctx.fillRect(anchorX - (element.align === 'center' ? tw / 2 : element.align === 'right' ? tw : 0), lineY + size, tw, Math.max(1, size / 20)) }
    lineY += lineHeight
  }
}

export const renderSlide = async (slide: Slide, decorationsOnly = false) => {
  const canvas = document.createElement('canvas')
  canvas.width = WIDTH; canvas.height = HEIGHT
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('瀏覽器無法建立投影片畫布。')
  drawTheme(ctx, slide)
  if (decorationsOnly) return canvas.toDataURL('image/png')
  for (const element of slide.elements) {
    const x = element.x / 100 * WIDTH; const y = element.y / 100 * HEIGHT
    const w = element.w / 100 * WIDTH; const h = element.h / 100 * HEIGHT
    if (element.type === 'shape') drawShape(ctx, element, x, y, w, h)
    else if (element.type === 'text') drawText(ctx, element, x, y, w, h)
    else if (element.type === 'image' && element.src) {
      const image = await loadImage(element.src)
      const scale = Math.min(w / image.width, h / image.height)
      const imageW = image.width * scale; const imageH = image.height * scale
      ctx.drawImage(image, x + (w - imageW) / 2, y + (h - imageH) / 2, imageW, imageH)
    }
  }
  return canvas.toDataURL('image/png')
}

export const exportPdf = async (title: string, slides: Slide[], onProgress?: (done: number) => void) => {
  const { jsPDF } = await import('jspdf')
  const document = new jsPDF({ orientation: 'landscape', unit: 'in', format: [SLIDE_W, SLIDE_H], compress: true })
  for (let index = 0; index < slides.length; index++) {
    if (index) document.addPage([SLIDE_W, SLIDE_H], 'landscape')
    document.addImage(await renderSlide(slides[index]!), 'PNG', 0, 0, SLIDE_W, SLIDE_H)
    onProgress?.(index + 1)
  }
  document.save(`${safePresentationFilename(title)}.pdf`)
}

export const exportPptx = async (title: string, slides: Slide[], onProgress?: (done: number) => void) => {
  const { default: PptxGenJS } = await import('pptxgenjs')
  const pptx = new PptxGenJS()
  pptx.layout = 'LAYOUT_WIDE'
  pptx.author = '590bbs'
  pptx.subject = title
  pptx.title = title
  for (let index = 0; index < slides.length; index++) {
    const slide = slides[index]!
    const page = pptx.addSlide()
    page.addImage({ data: await renderSlide(slide, true), x: 0, y: 0, w: SLIDE_W, h: SLIDE_H })
    for (const element of slide.elements) {
      const x = element.x / 100 * SLIDE_W; const y = element.y / 100 * SLIDE_H
      const w = element.w / 100 * SLIDE_W; const h = element.h / 100 * SLIDE_H
      if (element.type === 'image' && element.src) page.addImage({ data: element.src, x, y, sizing: { type: 'contain', w, h } })
      if (element.type === 'text') page.addText(element.text || '', {
        x, y, w, h, margin: 0, breakLine: false, valign: 'top',
        fontFace: element.fontFamily === 'serif' ? 'Georgia' : element.fontFamily === 'monospace' ? 'Consolas' : 'Aptos',
        fontSize: element.fontSize || 32, bold: element.bold, italic: element.italic, underline: element.underline ? { color: (element.color || '#1f2937').replace('#', '') } : undefined,
        color: (element.color || '#1f2937').replace('#', ''), align: element.align || 'left'
      })
      if (element.type === 'shape') {
        const shapeType = element.shape === 'ellipse' ? pptx.ShapeType.ellipse : element.shape === 'triangle' ? pptx.ShapeType.triangle : pptx.ShapeType.rect
        page.addShape(shapeType, { x, y: element.shape === 'line' ? y + h * .46 : y, w, h: element.shape === 'line' ? Math.max(.02, h * .08) : h,
          rotate: element.rotation || 0, line: { color: (element.fill || '#2563eb').replace('#', ''), transparency: 100 }, fill: { color: (element.fill || '#2563eb').replace('#', '') } })
      }
    }
    if (slide.notes) page.addNotes(slide.notes)
    onProgress?.(index + 1)
  }
  await pptx.writeFile({ fileName: `${safePresentationFilename(title)}.pptx` })
}
