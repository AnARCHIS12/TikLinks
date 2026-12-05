import { describe, it, expect } from 'vitest'
import { themeStyle, iconSrc } from './theme'

describe('themeStyle', () => {
  it('applique les couleurs et le fond personnalisés', () => {
    const style = themeStyle({ template: 'custom', custom_bg_color: '#123456', custom_bg_image: 'https://example.org/a.png' })
    expect(style['--bg']).toBe('#123456')
    expect(style.backgroundImage).toContain('url("https://example.org/a.png")')
  })

  it('ignore une image capable de sortir du CSS', () => {
    const style = themeStyle({ template: 'custom', custom_bg_image: 'https://example.org/a.png")' })
    expect(style.backgroundImage).toBeUndefined()
  })
})

describe('iconSrc', () => {
  it('distingue image locale, image distante et classe', () => {
    expect(iconSrc('assets/icons/militant.svg')).toBe('/assets/icons/militant.svg')
    expect(iconSrc('https://example.org/i.png')).toBe('https://example.org/i.png')
    expect(iconSrc('fa-solid fa-link')).toBeNull()
    expect(iconSrc('assets/icons/net/bluesky.svg')).toBe('/assets/icons/net/bluesky.svg')
    expect(iconSrc('assets/icons/net/inconnu.svg')).toBeNull()
    expect(iconSrc('fa-brands fa-diaspora')).toBeNull()
  })
})
