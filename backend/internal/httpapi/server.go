// Package httpapi expose l'API JSON et sert l'application Vue embarquée.
package httpapi

import (
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"tiklinks/internal/store"

	"github.com/gin-gonic/gin"
)

// Config règle le serveur.
type Config struct {
	Web            fs.FS    // application Vue compilée
	Assets         string   // dossier des icônes et polices
	SiteURL        string   // adresse publique, facultative
	TrustedProxies []string // relais autorisés à fournir X-Forwarded-For
	CaptchaOff     bool     // désactive la preuve de travail à l'inscription
}

type server struct {
	store   *store.Store
	cfg     Config
	captcha *captcha
}

const (
	maxBody    = 64 << 10
	csrfHeader = "X-TikLinks"
	policy     = "default-src 'self'; img-src 'self' data: https: http:; style-src 'self' 'unsafe-inline'; " +
		"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'self'"
)

// New construit le gestionnaire HTTP.
func New(s *store.Store, cfg Config) (http.Handler, error) {
	proof, err := newCaptcha()
	if err != nil {
		return nil, err
	}
	srv := &server{store: s, cfg: cfg, captcha: proof}
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), securityHeaders)
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}
	if len(cfg.TrustedProxies) == 0 {
		r.Use(warnUntrustedProxy())
	}
	api := r.Group("/api", srv.guard)
	api.GET("/me", srv.auth(srv.me))
	api.GET("/public/:username", srv.publicMember)
	api.GET("/captcha", srv.captchaState)
	api.GET("/challenge", srv.captchaChallenge)
	api.POST("/register", srv.register)
	api.POST("/login", srv.login)
	api.POST("/verify_totp", srv.verifyTOTP)
	api.POST("/logout", srv.logout)
	for path, handler := range map[string]memberHandler{
		"/save_profile": srv.saveProfile, "/save_admin_photo": srv.saveAdminPhoto,
		"/add_link": srv.addLink, "/delete_link": srv.deleteLink, "/toggle_link": srv.toggleLink,
		"/add_video": srv.addVideo, "/delete_video": srv.deleteVideo,
		"/change_password": srv.changePassword, "/generate_totp": srv.generateTOTP,
		"/enable_totp": srv.enableTOTP, "/disable_totp": srv.disableTOTP,
	} {
		api.POST(path, srv.auth(handler))
	}
	r.Static("/assets", cfg.Assets)
	r.GET("/robots.txt", robotsTxt)
	r.NoRoute(srv.spa)
	return r, nil
}

// warnUntrustedProxy signale une fois un relais non déclaré : tout le monde
// partagerait alors les mêmes compteurs de tentatives.
func warnUntrustedProxy() gin.HandlerFunc {
	var once sync.Once
	return func(c *gin.Context) {
		if c.GetHeader("X-Forwarded-For") != "" {
			once.Do(func() { log.Print("relais détecté : définis TIKLINKS_TRUSTED_PROXIES avec son adresse") })
		}
		c.Next()
	}
}

func robotsTxt(c *gin.Context) {
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte("User-agent: *\nDisallow: /\n"))
}

func securityHeaders(c *gin.Context) {
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Frame-Options", "SAMEORIGIN")
	c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
	c.Header("Permissions-Policy", "geolocation=(), camera=(), microphone=()")
	c.Header("X-Robots-Tag", "noindex, nofollow, noarchive, nosnippet")
	c.Header("Content-Security-Policy", policy)
	c.Next()
}

// guard borne la taille des requêtes et bloque les écritures intersites :
// l'en-tête personnalisé ne peut pas être émis par un autre site sans CORS.
func (s *server) guard(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	if c.Request.Method == http.MethodPost {
		if c.GetHeader(csrfHeader) != "1" || !s.sameOrigin(c.Request) {
			fail(c, http.StatusForbidden, "forbidden")
			c.Abort()
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)
		if err := c.Request.ParseForm(); err != nil {
			fail(c, http.StatusRequestEntityTooLarge, "bad_request")
			c.Abort()
			return
		}
	}
	c.Next()
}

func (s *server) sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if u.Host == r.Host {
		return true
	}
	site, err := url.Parse(s.cfg.SiteURL)
	return err == nil && site.Host != "" && u.Host == site.Host
}

func (s *server) secureCookies(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") ||
		strings.HasPrefix(s.cfg.SiteURL, "https://")
}

// errorMessages : un code stable par erreur, que l'interface traduit.
// Le texte français reste la valeur de repli.
var errorMessages = map[string]string{
	"session_expired":        "Session expirée.",
	"too_many":               "Trop de tentatives. Réessaie plus tard.",
	"captcha":                "La vérification anti-robot a échoué. Recoche la case.",
	"bad_credentials_format": "Pseudo 3-32 caractères (lettres, chiffres, . _ -), mot de passe de 8 à 72 caractères.",
	"username_taken":         "Nom d'utilisateur déjà pris.",
	"bad_login":              "Identifiants incorrects.",
	"totp_expired":           "Session 2FA expirée.",
	"bad_code":               "Code 2FA invalide.",
	"password_length":        "Le nouveau mot de passe doit faire de 8 à 72 caractères.",
	"password_mismatch":      "Les mots de passe ne correspondent pas.",
	"bad_current_password":   "Mot de passe actuel incorrect.",
	"admin_photo_url":        "La photo admin doit être une URL http(s).",
	"bad_reset_password":     "Mot de passe incorrect pour réinitialiser la 2FA.",
	"totp_missing":           "Génère d'abord une clé 2FA.",
	"bad_password":           "Mot de passe incorrect.",
	"totp_changed":           "La clé 2FA a changé. Recommence.",
	"forbidden":              "Requête refusée.",
	"bad_request":            "Requête invalide ou trop volumineuse.",
	"internal":               "Erreur interne.",
	"not_found":              "Page introuvable.",
	"profile_too_long":       "Nom affiché ou bio trop long.",
	"profile_url":            "Le lien du profil doit commencer par http:// ou https://.",
	"avatar_url":             "L'avatar doit être une URL http(s).",
	"background_url":         "L'image de fond doit être une URL http(s) valide et sécurisée.",
	"bad_number":             "Valeur numérique invalide.",
	"link_title":             "Titre obligatoire (200 caractères au plus).",
	"link_url":               "URL invalide. Utilise http(s), mailto ou tel.",
	"video_url":              "URL refusée : seules les vidéos de réseaux sociaux libres sont acceptées (PeerTube, Odysee, Mastodon, Pixelfed…).",
	"video_fields":           "Légende trop longue ou URL de vignette invalide.",
	"limit":                  "Limite atteinte : supprime un élément avant d'en ajouter.",
}

func fail(c *gin.Context, status int, code string) {
	c.JSON(status, gin.H{"error": errorMessages[code], "code": code})
}

// internal journalise la cause et répond sans la divulguer.
func internal(c *gin.Context, err error) {
	log.Printf("erreur sur %s : %v", c.FullPath(), err)
	fail(c, http.StatusInternalServerError, "internal")
}

func done(c *gin.Context, err error) {
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
