package httpapi

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"tiklinks/internal/security"
	"tiklinks/internal/store"

	"github.com/gin-gonic/gin"
	qrcode "github.com/skip2/go-qrcode"
)

// changePassword remplace le mot de passe et déconnecte les autres sessions.
func (s *server) changePassword(c *gin.Context, m store.Member) {
	next := c.PostForm("new_password")
	if len(next) < 8 || len(next) > security.MaxPassword {
		fail(c, http.StatusBadRequest, "Le nouveau mot de passe doit faire de 8 à 72 caractères.")
		return
	}
	if next != c.PostForm("confirm_password") {
		fail(c, http.StatusBadRequest, "Les mots de passe ne correspondent pas.")
		return
	}
	if !s.checkPassword(c, m, c.PostForm("current_password"), "Mot de passe actuel incorrect.") {
		return
	}
	hash, err := security.HashPassword(next)
	if err == nil {
		err = s.store.SetPassword(m.ID, hash)
	}
	if err == nil {
		err = s.store.DeleteMemberSessions(m.ID)
	}
	if err == nil {
		err = s.openSession(c, m.ID, sessionCookie, false, sessionTTL)
	}
	done(c, err)
}

func (s *server) saveAdminPhoto(c *gin.Context, m store.Member) {
	photo := strings.TrimSpace(c.PostForm("admin_avatar_url"))
	if photo != "" && (!security.IsPublicURL(photo) || tooLong(photo, maxURL)) {
		fail(c, http.StatusBadRequest, "La photo admin doit être une URL http(s).")
		return
	}
	done(c, s.store.SetAdminAvatar(m.ID, photo))
}

// totpSetup décrit une clé en attente d'activation, avec son QR code local.
func totpSetup(m store.Member) (gin.H, error) {
	png, err := qrcode.Encode(security.OTPAuthURI(m.Username, m.TOTPSecret), qrcode.Medium, 320)
	if err != nil {
		return nil, fmt.Errorf("QR code : %w", err)
	}
	return gin.H{"secret": m.TOTPSecret, "qr": "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)}, nil
}

// generateTOTP crée une clé ; le mot de passe est exigé si la 2FA est active.
func (s *server) generateTOTP(c *gin.Context, m store.Member) {
	if m.TOTPEnabled == 1 &&
		!s.checkPassword(c, m, c.PostForm("password"), "Mot de passe incorrect pour réinitialiser la 2FA.") {
		return
	}
	secret, err := security.NewTOTPSecret()
	if err == nil {
		err = s.store.SetTOTP(m.ID, secret, false)
	}
	if err != nil {
		internal(c, err)
		return
	}
	m.TOTPSecret = secret
	setup, err := totpSetup(m)
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, setup)
}

// enableTOTP exige le mot de passe et le code, puis ferme les autres sessions.
func (s *server) enableTOTP(c *gin.Context, m store.Member) {
	if m.TOTPSecret == "" {
		fail(c, http.StatusBadRequest, "Génère d'abord une clé 2FA.")
		return
	}
	if !s.checkPassword(c, m, c.PostForm("password"), "Mot de passe incorrect.") || !s.consumeTOTP(c, m) {
		return
	}
	enabled, err := s.store.EnableTOTP(m.ID, m.TOTPSecret)
	if err != nil {
		internal(c, err)
		return
	}
	if !enabled {
		fail(c, http.StatusConflict, "La clé 2FA a changé. Recommence.")
		return
	}
	token, err := c.Cookie(s.cookieName(c.Request, sessionCookie))
	if err != nil {
		internal(c, err)
		return
	}
	done(c, s.store.DeleteOtherSessions(m.ID, security.TokenDigest(token)))
}

func (s *server) disableTOTP(c *gin.Context, m store.Member) {
	if !s.checkPassword(c, m, c.PostForm("password"), "Mot de passe incorrect.") {
		return
	}
	done(c, s.store.SetTOTP(m.ID, "", false))
}
