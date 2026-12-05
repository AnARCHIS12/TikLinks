import { describe, it, expect, beforeEach, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useAuthStore } from './auth'
import { api } from '../api'

describe('store auth', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.restoreAllMocks()
  })

  it('état initial : déconnecté', () => {
    const auth = useAuthStore()
    expect(auth.isLoggedIn).toBe(false)
    expect(auth.member).toBeNull()
    expect(auth.links).toEqual([])
    expect(auth.videos).toEqual([])
  })

  it('fetchMe remplit le profil, les liens et les vidéos', async () => {
    vi.spyOn(api, 'me').mockResolvedValue({
      member: { id: 1, username: 'alice', display_name: 'Alice' },
      links: [{ id: 1, title: 'Site', url: 'https://example.com', active: 1 }],
      videos: [{ id: 1, video_url: 'https://peertube.exemple.fr/w/abc123' }],
    })

    const auth = useAuthStore()
    const ok = await auth.fetchMe()

    expect(ok).toBe(true)
    expect(auth.isLoggedIn).toBe(true)
    expect(auth.member.username).toBe('alice')
    expect(auth.links).toHaveLength(1)
    expect(auth.videos).toHaveLength(1)
  })

  it('fetchMe échoue sans session', async () => {
    vi.spyOn(api, 'me').mockRejectedValue(new Error('Non connecté.'))

    const auth = useAuthStore()
    const ok = await auth.fetchMe()

    expect(ok).toBe(false)
    expect(auth.isLoggedIn).toBe(false)
    expect(auth.error).toBe('Non connecté.')
  })

  it('login renvoie needTotp quand la 2FA est active', async () => {
    vi.spyOn(api, 'login').mockResolvedValue({ need_totp: true, member_id: 42 })

    const auth = useAuthStore()
    const result = await auth.login('alice', 'secret123')

    expect(result.needTotp).toBe(true)
    // L'identifiant n'est plus confié au navigateur.
    expect(result.memberId).toBeUndefined()
    expect(auth.isLoggedIn).toBe(false)
  })

  it('login réussi appelle fetchMe', async () => {
    vi.spyOn(api, 'login').mockResolvedValue({ ok: true })
    vi.spyOn(api, 'me').mockResolvedValue({
      member: { id: 1, username: 'alice' },
      links: [],
      videos: [],
    })

    const auth = useAuthStore()
    const result = await auth.login('alice', 'secret123')

    expect(result.needTotp).toBe(false)
    expect(auth.isLoggedIn).toBe(true)
  })

  it('login échoue avec un mauvais mot de passe', async () => {
    vi.spyOn(api, 'login').mockRejectedValue(new Error('Identifiants incorrects.'))

    const auth = useAuthStore()
    const result = await auth.login('alice', 'faux')

    expect(result.failed).toBe(true)
    expect(auth.error).toBe('Identifiants incorrects.')
    expect(auth.isLoggedIn).toBe(false)
  })

  it('logout vide la session', async () => {
    vi.spyOn(api, 'me').mockResolvedValue({
      member: { id: 1, username: 'alice' },
      links: [{ id: 1 }],
      videos: [],
    })
    vi.spyOn(api, 'logout').mockResolvedValue({ ok: true })

    const auth = useAuthStore()
    await auth.fetchMe()
    expect(auth.isLoggedIn).toBe(true)

    await auth.logout()
    expect(auth.isLoggedIn).toBe(false)
    expect(auth.links).toEqual([])
  })

  it('addLink ajoute le lien puis recharge', async () => {
    vi.spyOn(api, 'addLink').mockResolvedValue({ ok: true, link_id: 2 })
    vi.spyOn(api, 'me').mockResolvedValue({
      member: { id: 1, username: 'alice' },
      links: [
        { id: 1, title: 'Ancien', active: 1 },
        { id: 2, title: 'Nouveau', active: 1 },
      ],
      videos: [],
    })

    const auth = useAuthStore()
    const ok = await auth.addLink({ title: 'Nouveau', url: 'https://example.org' })

    expect(ok).toBe(true)
    expect(auth.links).toHaveLength(2)
  })

  it('toggleLink inverse le champ active localement', async () => {
    vi.spyOn(api, 'me').mockResolvedValue({
      member: { id: 1, username: 'alice' },
      links: [{ id: 7, title: 'Lien', active: 1 }],
      videos: [],
    })
    vi.spyOn(api, 'toggleLink').mockResolvedValue({ ok: true })

    const auth = useAuthStore()
    await auth.fetchMe()
    await auth.toggleLink(7)

    expect(auth.links[0].active).toBe(0)

    await auth.toggleLink(7)
    expect(auth.links[0].active).toBe(1)
  })

  it('deleteLink retire le lien de la liste', async () => {
    vi.spyOn(api, 'me').mockResolvedValue({
      member: { id: 1, username: 'alice' },
      links: [
        { id: 1, title: 'A' },
        { id: 2, title: 'B' },
      ],
      videos: [],
    })
    vi.spyOn(api, 'deleteLink').mockResolvedValue({ ok: true })

    const auth = useAuthStore()
    await auth.fetchMe()
    await auth.deleteLink(1)

    expect(auth.links).toHaveLength(1)
    expect(auth.links[0].id).toBe(2)
  })

  it('publicUrl construit l URL publique', async () => {
    vi.spyOn(api, 'me').mockResolvedValue({
      member: { id: 1, username: 'bob' },
      links: [],
      videos: [],
    })

    const auth = useAuthStore()
    expect(auth.publicUrl).toBe('')
    await auth.fetchMe()
    expect(auth.publicUrl).toBe(`${window.location.origin}/u/bob`)
  })
})
