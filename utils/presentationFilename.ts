export const safePresentationFilename = (title: string) =>
  title.trim().replace(/[\\/:*?"<>|\x00-\x1f]/g, '_').slice(0, 80) || '簡報'
