package security

import (
	"net/url"
	"strings"
)

// freeNetworkHosts liste les hébergeurs de vidéos librement acceptés.
// Les suffixes correspondants (sous-domaines inclus) sont autorisés.
var freeNetworkHosts = []string{
	"odysee.com",        // Odysee
	"lbry.tv",           // LBRY, ancêtre d'Odysee
	"archive.org",       // Internet Archive
	"pixelfed.social",   // Pixelfed (instance de référence)
	"media.ccc.de",      // Chaos Computer Club
	"framatube.org",     // PeerTube de Framasoft
	"peertube.tv",       // PeerTube
	"tilvids.com",       // PeerTube
	"video.blender.org", // PeerTube de la Fondation Blender
}

// proprietaryHosts liste les réseaux sociaux propriétaires explicitement
// refusés. Elle est nécessaire car certains (YouTube) utilisent une URL de la
// forme /@pseudo, identique à celle du Fediverse.
var proprietaryHosts = []string{
	"youtube.com", "youtu.be", "tiktok.com", "vimeo.com", "dailymotion.com",
	"twitter.com", "x.com", "instagram.com", "facebook.com", "threads.net",
	"snapchat.com", "twitch.tv", "reddit.com", "linkedin.com", "pinterest.com",
}

func matchesHost(host, allowed string) bool {
	return host == allowed || strings.HasSuffix(host, "."+allowed)
}

// IsFreeNetworkVideoURL accepte uniquement les URL de vidéo publiées sur un
// réseau social libre. Les réseaux propriétaires (TikTok, YouTube, Vimeo,
// Dailymotion…) sont refusés.
//
// Deux cas ne peuvent pas être listés par hébergeur car ils sont auto-hébergés :
//   - PeerTube, reconnu par la structure de son URL (/w/, /videos/watch/, /v/) ;
//   - le Fediverse (Mastodon, Pixelfed auto-hébergé…), reconnu par le motif
//     /@pseudo dans le chemin.
func IsFreeNetworkVideoURL(raw string) bool {
	if !IsPublicURL(raw) {
		return false
	}

	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	path := strings.ToLower(u.Path)

	// Liste noire des réseaux propriétaires : vérifiée en premier.
	for _, denied := range proprietaryHosts {
		if matchesHost(host, denied) {
			return false
		}
	}

	// Liste blanche des hébergeurs libres.
	for _, allowed := range freeNetworkHosts {
		if matchesHost(host, allowed) {
			return true
		}
	}

	// PeerTube : instance auto-hébergée, URL de la forme /w/<identifiant>.
	if strings.Contains(path, "/w/") ||
		strings.Contains(path, "/videos/watch/") ||
		strings.Contains(path, "/v/") {
		return true
	}

	// Fediverse : /@pseudo (Mastodon, Pixelfed, Pleroma…).
	if strings.Contains(path, "/@") {
		return true
	}

	return false
}
