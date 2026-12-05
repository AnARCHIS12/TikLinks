package security

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// MilitantIcon est l'unique icône servie en local.
const MilitantIcon = "assets/icons/militant.svg"

const defaultIcon = "fa-solid fa-link"

// networkIcons liste les logos servis depuis assets/icons/net.
var networkIcons = func() map[string]bool {
	set := map[string]bool{}
	for _, name := range strings.Fields("fediverse activitypub mastodon bluesky pixelfed peertube lemmy " +
		"gotosocial akkoma pleroma misskey friendica hubzilla mobilizon funkwhale bookwyrm " +
		"writefreely castopod owncast loops mbin piefed") {
		set["assets/icons/net/"+name+".svg"] = true
	}
	return set
}()

var (
	usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,32}$`)
	colorRe    = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	iconRe     = regexp.MustCompile(`^fa(?:-[a-z]+)? fa-[a-z0-9-]+(?: fa-[a-z0-9-]+)*$`)
	templates  = []string{"cyberpunk", "punk", "artiste", "vaporwave", "minimaliste", "custom"}
)

// ValidUsername applique la règle de la version PHP.
func ValidUsername(name string) bool { return usernameRe.MatchString(name) }

// ValidTemplate retombe sur le thème par défaut pour une valeur inconnue.
func ValidTemplate(name string) string {
	if slices.Contains(templates, name) {
		return name
	}
	return templates[0]
}

// ValidColor n'accepte que la forme #rrggbb.
func ValidColor(color, fallback string) string {
	color = strings.TrimSpace(color)
	if colorRe.MatchString(color) {
		return strings.ToLower(color)
	}
	return fallback
}

// IsPublicURL accepte les adresses http(s) pourvues d'un hôte.
func IsPublicURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

// IsLinkURL accepte en plus les adresses mailto et tel.
func IsLinkURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.Scheme == "mailto" || u.Scheme == "tel" {
		return u.Opaque != ""
	}
	return IsPublicURL(raw)
}

// IsCSSURL refuse tout caractère capable de sortir d'un url("...") CSS.
func IsCSSURL(raw string) bool {
	return IsPublicURL(raw) && !strings.ContainsAny(raw, "<>\"'\\(); \t\r\n")
}

// NormalizeIcon reprend la règle de la version PHP.
func NormalizeIcon(icon string) string {
	icon = strings.TrimSpace(icon)
	switch {
	case icon == MilitantIcon, icon == "https://militant.revlibertaire.com/assets/favicon.svg":
		return MilitantIcon
	case networkIcons[icon], IsPublicURL(icon), iconRe.MatchString(icon):
		return icon
	}
	return defaultIcon
}
