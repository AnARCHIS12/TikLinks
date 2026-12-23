// Traduction sans dépendance. L'espéranto est la langue d'accueil.
import { ref } from 'vue'
import messages from './messages'

export const locales = [
  { code: 'eo', name: 'Esperanto' },
  { code: 'fr', name: 'Français' },
  { code: 'en', name: 'English' },
  { code: 'es', name: 'Español' },
]

const STORAGE_KEY = 'tiklinks-lang'
const indexOf = (code) => locales.findIndex((l) => l.code === code)

function initialLocale() {
  try {
    const saved = window.localStorage.getItem(STORAGE_KEY)
    if (indexOf(saved) >= 0) return saved
  } catch {
    // Stockage refusé par le navigateur : langue d'accueil.
  }
  return locales[0].code
}

export const locale = ref(initialLocale())

export function t(key, params = {}) {
  const entry = Object.hasOwn(messages, key) ? messages[key] : null
  // Une clé inconnue (nom propre, marque) est rendue telle quelle.
  if (!entry) return key
  return entry[indexOf(locale.value)].replace(/\{(\w+)\}/g, (_, name) => String(params[name] ?? ''))
}

function applyToDocument() {
  document.documentElement.lang = locale.value
  document.title = t('meta.title')
}

export function setLocale(code) {
  if (indexOf(code) < 0) return
  locale.value = code
  applyToDocument()
  try {
    window.localStorage.setItem(STORAGE_KEY, code)
  } catch {
    // Choix non mémorisé, mais appliqué à la page en cours.
  }
}

applyToDocument()
