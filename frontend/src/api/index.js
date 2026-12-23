import { t } from '../i18n'

// Client API : toutes les requêtes passent par fetch avec les cookies de session.
async function request(path, { method = 'GET', body = null } = {}) {
  const options = {
    method,
    credentials: 'include',
    // En-tête exigé par le serveur contre les requêtes intersites.
    headers: method === 'POST' ? { 'X-TikLinks': '1' } : {},
  }

  if (body) {
    options.headers['Content-Type'] = 'application/x-www-form-urlencoded'
    options.body = new URLSearchParams(body).toString()
  }

  const response = await fetch(path, options)

  let data = null
  try {
    data = await response.json()
  } catch {
    data = null
  }

  if (!response.ok) {
    // Le serveur donne un code, traduit ici ; son texte sert de repli.
    const key = data?.code ? `errors.${data.code}` : ''
    const translated = key ? t(key) : ''
    const fallback = data?.error || t('errors.network')
    throw new Error(translated && translated !== key ? translated : fallback)
  }

  return data
}

export const api = {
  // Profil public
  getPublicProfile: (username) => request(`/api/public/${encodeURIComponent(username)}`),

  // Session
  me: () => request('/api/me'),
  captcha: () => request('/api/captcha'),
  register: (body) => request('/api/register', { method: 'POST', body }),
  login: (body) => request('/api/login', { method: 'POST', body }),
  logout: () => request('/api/logout', { method: 'POST' }),

  // Profil
  saveProfile: (body) => request('/api/save_profile', { method: 'POST', body }),

  // Liens
  addLink: (body) => request('/api/add_link', { method: 'POST', body }),
  deleteLink: (linkId) => request('/api/delete_link', { method: 'POST', body: { link_id: linkId } }),
  toggleLink: (linkId) => request('/api/toggle_link', { method: 'POST', body: { link_id: linkId } }),

  // Vidéos
  addVideo: (body) => request('/api/add_video', { method: 'POST', body }),
  deleteVideo: (videoId) => request('/api/delete_video', { method: 'POST', body: { video_id: videoId } }),

  // Compte
  changePassword: (body) => request('/api/change_password', { method: 'POST', body }),
  generateTotp: (password = '') => request('/api/generate_totp', { method: 'POST', body: { password } }),
  saveAdminPhoto: (url) => request('/api/save_admin_photo', { method: 'POST', body: { admin_avatar_url: url } }),
  enableTotp: (code, password) => request('/api/enable_totp', { method: 'POST', body: { totp_code: code, password } }),
  disableTotp: (password) => request('/api/disable_totp', { method: 'POST', body: { password } }),
  verifyTotp: (body) => request('/api/verify_totp', { method: 'POST', body }),
}
