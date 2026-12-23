import { networks } from './networks'

// Thèmes repris de la version PHP.
const presets = {
  cyberpunk: { bg: '#0a0a0f', card: 'rgba(0,255,255,0.05)', border: '#00ffff', text: '#00ffff', sub: '#ff00ff', btn: 'linear-gradient(90deg,#00ffff,#ff00ff)', btnTxt: '#000', glow: '0 0 20px #00ffff55, 0 0 40px #ff00ff33', font: "'Segoe UI', Arial, sans-serif" },
  punk: { bg: '#111', card: 'rgba(255,20,20,0.08)', border: '#ff1414', text: '#fff', sub: '#ff1414', btn: 'linear-gradient(90deg,#ff1414,#ff6600)', btnTxt: '#fff', glow: '0 0 15px #ff141466', font: 'Arial, sans-serif' },
  artiste: { bg: '#1a1008', card: 'rgba(255,200,80,0.07)', border: '#d4a017', text: '#f0d080', sub: '#c8860a', btn: 'linear-gradient(135deg,#d4a017,#8b4513)', btnTxt: '#fff', glow: '0 0 20px #d4a01744', font: "Georgia, 'Times New Roman', serif" },
  vaporwave: { bg: '#1a0933', card: 'rgba(255,120,220,0.08)', border: '#ff78dc', text: '#ffe4f7', sub: '#b4a0ff', btn: 'linear-gradient(90deg,#ff78dc,#b4a0ff)', btnTxt: '#1a0933', glow: '0 0 25px #ff78dc55, 0 0 50px #b4a0ff33', font: "'Trebuchet MS', Arial, sans-serif" },
  minimaliste: { bg: '#f5f5f0', card: '#fff', border: '#222', text: '#111', sub: '#555', btn: 'linear-gradient(90deg,#111,#333)', btnTxt: '#fff', glow: '0 2px 20px rgba(0,0,0,0.12)', font: 'system-ui, -apple-system, sans-serif' },
}

export const customColors = [
  { key: 'custom_bg_color', label: 'color.bg', fallback: '#101018' },
  { key: 'custom_card_color', label: 'color.card', fallback: '#ffffff' },
  { key: 'custom_border_color', label: 'color.border', fallback: '#111111' },
  { key: 'custom_text_color', label: 'color.text', fallback: '#ffffff' },
  { key: 'custom_sub_color', label: 'color.sub', fallback: '#d0d0d0' },
  { key: 'custom_button_color', label: 'color.button', fallback: '#ffffff' },
  { key: 'custom_button_text_color', label: 'color.buttonText', fallback: '#111111' },
]

function customPreset(member) {
  const c = Object.fromEntries(customColors.map((f) => [f.key, member[f.key] || f.fallback]))
  return {
    bg: c.custom_bg_color,
    card: `color-mix(in srgb, ${c.custom_card_color} 20%, transparent)`,
    border: c.custom_border_color,
    text: c.custom_text_color,
    sub: c.custom_sub_color,
    btn: `linear-gradient(90deg,${c.custom_button_color},${c.custom_border_color})`,
    btnTxt: c.custom_button_text_color,
    glow: `0 0 20px color-mix(in srgb, ${c.custom_border_color} 35%, transparent)`,
    font: 'system-ui, -apple-system, sans-serif',
    bgImage: member.custom_bg_image || '',
  }
}

export function themeStyle(member) {
  if (!member) return {}
  const p = member.template === 'custom' ? customPreset(member) : presets[member.template] || presets.cyberpunk
  const style = {
    '--bg': p.bg, '--card': p.card, '--border': p.border, '--text': p.text, '--sub': p.sub,
    '--btn': p.btn, '--btn-txt': p.btnTxt, '--glow': p.glow,
    '--neon': p.border, '--magenta': p.sub,
    backgroundColor: p.bg, color: p.text, fontFamily: p.font,
  }
  // Le serveur refuse tout caractère capable de sortir de url("...").
  if (p.bgImage && !/[<>"'\\();\s]/.test(p.bgImage)) {
    // Voile sombre repris du PHP pour garder le texte lisible.
    style.backgroundImage = `linear-gradient(rgba(0,0,0,.45),rgba(0,0,0,.45)), url("${p.bgImage}")`
    style.backgroundSize = 'cover'
    style.backgroundPosition = 'center'
  }
  return style
}

export function iconSrc(icon) {
  if (!icon) return null
  if (icon === 'assets/icons/militant.svg' || networks.some((n) => n.icon === icon && icon.endsWith('.svg'))) {
    return `/${icon}`
  }
  return /^https?:\/\//i.test(icon) ? icon : null
}
