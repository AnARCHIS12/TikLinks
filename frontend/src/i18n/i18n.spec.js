import { readdirSync, readFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { describe, it, expect } from 'vitest'
import messages from './messages'
import { locales, setLocale, t } from '.'

const placeholders = (text) => (text.match(/\{\w+\}/g) || []).sort().join()

function sources(dir) {
  return readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
    if (e.isDirectory()) return sources(join(dir, e.name))
    return /\.(vue|js)$/.test(e.name) && !e.name.endsWith('.spec.js') ? [join(dir, e.name)] : []
  })
}

describe('traductions', () => {
  it('donne un texte par langue, avec les mêmes paramètres', () => {
    for (const [key, texts] of Object.entries(messages)) {
      expect(texts, key).toHaveLength(locales.length)
      for (const text of texts) {
        expect(text.trim(), key).not.toBe('')
        expect(placeholders(text), key).toBe(placeholders(texts[0]))
      }
    }
  })

  it('connaît toutes les clés utilisées par l\'interface', () => {
    for (const file of sources(resolve(process.cwd(), 'src'))) {
      for (const [, key] of readFileSync(file, 'utf8').matchAll(/\bt\(\s*'([^']+)'/g)) {
        expect(Object.hasOwn(messages, key), `${key} dans ${file}`).toBe(true)
      }
    }
  })

  it('change de langue et la mémorise', () => {
    setLocale('en')
    expect(t('links.list', { count: 3 })).toBe('MY LINKS (3)')
    expect(document.documentElement.lang).toBe('en')
    expect(localStorage.getItem('tiklinks-lang')).toBe('en')
    setLocale('xx')
    expect(t('auth.password')).toBe('Password')
    expect(t('PeerTube')).toBe('PeerTube')
    setLocale('eo')
  })
})
