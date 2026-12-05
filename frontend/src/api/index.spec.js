import { describe, it, expect, beforeEach, vi } from 'vitest'
import { api } from './index'

function mockFetch(status, body) {
  const response = {
    ok: status >= 200 && status < 300,
    status,
    json: async () => body,
  }
  vi.spyOn(globalThis, 'fetch').mockResolvedValue(response)
  return response
}

describe('client API', () => {
  beforeEach(() => {
    vi.restoreAllMocks()
  })

  it('getPublicProfile interroge le bon endpoint', async () => {
    mockFetch(200, { member: { username: 'alice' }, links: [], videos: [] })

    const data = await api.getPublicProfile('alice')

    expect(fetch).toHaveBeenCalledWith('/api/public/alice', expect.objectContaining({ method: 'GET' }))
    expect(data.member.username).toBe('alice')
  })

  it('encode correctement les pseudo spéciaux', async () => {
    mockFetch(200, { member: {}, links: [], videos: [] })

    await api.getPublicProfile('jean/michel')

    expect(fetch).toHaveBeenCalledWith('/api/public/jean%2Fmichel', expect.anything())
  })

  it('register envoie un POST formulé', async () => {
    mockFetch(201, { ok: true, member_id: 1 })

    await api.register({ username: 'alice', password: 'secret123' })

    const [url, options] = fetch.mock.calls[0]
    expect(url).toBe('/api/register')
    expect(options.method).toBe('POST')
    expect(options.credentials).toBe('include')
    expect(options.headers['Content-Type']).toBe('application/x-www-form-urlencoded')
    expect(options.body).toBe('username=alice&password=secret123')
  })

  it('login retourne need_totp quand présent', async () => {
    mockFetch(200, { need_totp: true, member_id: 42 })

    const data = await api.login({ username: 'alice', password: 'secret123' })

    expect(data.need_totp).toBe(true)
    expect(data.member_id).toBe(42)
  })

  it('deleteLink envoie link_id', async () => {
    mockFetch(200, { ok: true })

    await api.deleteLink(12)

    const [, options] = fetch.mock.calls[0]
    expect(options.body).toBe('link_id=12')
  })

  it('lance une erreur avec le message du serveur', async () => {
    mockFetch(400, { error: "Nom d'utilisateur déjà pris." })

    await expect(api.register({ username: 'a', password: 'b' })).rejects.toThrow(
      "Nom d'utilisateur déjà pris."
    )
  })

  it("lance une erreur générique si le corps n'est pas JSON", async () => {
    const response = {
      ok: false,
      status: 500,
      json: async () => {
        throw new Error('pas du JSON')
      },
    }
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(response)

    await expect(api.me()).rejects.toThrow('Erreur réseau.')
  })

  it('logout est un POST sans corps', async () => {
    mockFetch(200, { ok: true })

    await api.logout()

    const [url, options] = fetch.mock.calls[0]
    expect(url).toBe('/api/logout')
    expect(options.method).toBe('POST')
    expect(options.body).toBeUndefined()
  })
})
