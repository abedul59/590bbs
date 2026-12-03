export const palettes = [
  { id: 'classic', name: '經典', colors: ['#ffffff', '#172554', '#2563eb', '#eff6ff'] },
  { id: 'forest', name: '森林', colors: ['#f7f9f4', '#193c34', '#3c8d68', '#e1eee3'] },
  { id: 'sunset', name: '夕照', colors: ['#fff7ef', '#6f2c41', '#e67a52', '#ffe2cd'] },
  { id: 'ocean', name: '海洋', colors: ['#effbff', '#123b58', '#0891b2', '#c9eff7'] },
  { id: 'lavender', name: '薰衣草', colors: ['#faf6ff', '#352857', '#8b5cf6', '#ebe1ff'] },
  { id: 'ink', name: '墨夜', colors: ['#111827', '#f9fafb', '#38bdf8', '#334155'] },
  { id: 'rose', name: '玫瑰', colors: ['#fff5f7', '#62283c', '#df6485', '#ffdce5'] },
  { id: 'sand', name: '暖沙', colors: ['#faf6ee', '#4f3d30', '#bd8b55', '#eaddc9'] },
  { id: 'mint', name: '薄荷', colors: ['#edfff9', '#164e46', '#0d9488', '#c9f2e6'] },
  { id: 'gold', name: '金典', colors: ['#1c1b22', '#fff9e8', '#d6a941', '#44404a'] }
] as const

export const themeVariants = [
  { id: 'plain', name: '簡約' },
  { id: 'band', name: '色帶' },
  { id: 'corner', name: '角飾' },
  { id: 'split', name: '分割' },
  { id: 'halo', name: '光暈' }
] as const

export const themes = palettes.flatMap(palette => themeVariants.map(variant => ({
  id: `${palette.id}-${variant.id}`,
  name: `${palette.name}・${variant.name}`,
  palette: palette.id,
  variant: variant.id,
  background: palette.colors[0],
  foreground: palette.colors[1],
  accent: palette.colors[2],
  soft: palette.colors[3]
})))

export const transitions = [
  ['none', '無'], ['fade', '淡入'], ['fade-out', '淡出淡入'],
  ['slide-left', '向左滑入'], ['slide-right', '向右滑入'], ['slide-up', '向上滑入'], ['slide-down', '向下滑入'],
  ['zoom-in', '放大'], ['zoom-out', '縮小'], ['rotate-left', '左旋'], ['rotate-right', '右旋'],
  ['flip-x', '水平翻轉'], ['flip-y', '垂直翻轉'], ['wipe-left', '向左擦入'], ['wipe-right', '向右擦入'],
  ['wipe-up', '向上擦入'], ['wipe-down', '向下擦入'], ['iris', '圓形展開'], ['blur', '模糊聚焦'], ['bounce', '彈入']
] as const

export const layoutOptions = [
  { id: 'blank', name: '空白' }, { id: 'title', name: '封面' }, { id: 'title-body', name: '標題與內文' },
  { id: 'two-columns', name: '雙欄' }, { id: 'section', name: '章節標題' }, { id: 'quote', name: '引言' }
] as const

export const getTheme = (id?: string) => themes.find(theme => theme.id === id) || themes[0]!
export const getThemeStyle = (id?: string) => {
  const theme = getTheme(id)
  const accent = theme.accent
  const soft = theme.soft
  const backgrounds: Record<string, string> = {
    plain: 'none',
    band: `linear-gradient(90deg, ${accent} 0 3%, transparent 3% 100%)`,
    corner: `linear-gradient(135deg, ${soft} 0 19%, transparent 19% 100%)`,
    split: `linear-gradient(120deg, transparent 0 68%, ${soft} 68% 100%)`,
    halo: `radial-gradient(circle at 85% 18%, ${soft} 0 17%, transparent 46%)`
  }
  return { backgroundColor: theme.background, backgroundImage: backgrounds[theme.variant] }
}
