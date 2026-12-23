export type PresentationMode = 'local' | 'google' | 'none'

// Opens a blank deck in the visitor's own Google account, so the site needs no OAuth setup.
export const NEW_GOOGLE_PRESENTATION_URL = 'https://slides.new'

export const isGooglePresentationUrl = (value: unknown): boolean => {
  if (typeof value !== 'string') return false
  try {
    const url = new URL(value.trim())
    return url.protocol === 'https:' && url.hostname === 'docs.google.com' &&
      /^\/(?:a\/[^/]+\/)?presentation\/(?:u\/\d+\/)?d\/(?:e\/)?[\w-]{10,}(?:\/|$)/.test(url.pathname)
  } catch {
    return false
  }
}
