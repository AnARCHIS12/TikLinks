import { existsSync, readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { networks } from './networks'

describe('networks', () => {
  const files = networks.filter((n) => n.icon.startsWith('assets/icons/net/')).map((n) => n.icon)

  it('ne référence que des logos présents', () => {
    for (const file of files) expect(existsSync(`../${file}`), file).toBe(true)
  })

  it('reste alignée avec la liste acceptée par le serveur', () => {
    const go = readFileSync('../backend/internal/security/validate.go', 'utf8')
    const list = go.match(/strings\.Fields\(([\s\S]*?)\) \{/)[1]
    const names = [...list.matchAll(/"([^"]*)"/g)].map((m) => m[1]).join('').trim().split(/\s+/)
    expect(files).toEqual(names.map((n) => `assets/icons/net/${n}.svg`))
  })
})
