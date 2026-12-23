package httpapi

import (
	"errors"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"tiklinks/internal/security"
	"tiklinks/internal/store"

	"github.com/gin-gonic/gin"
)

const (
	sessionCookie = "tiklinks_session"
	pendingCookie = "tiklinks_totp"
	sessionTTL    = 7 * 24 * time.Hour
	pendingTTL    = 5 * time.Minute
	attemptWindow = 15 * time.Minute
	maxAttempts   = 5
	maxPerAddress = 30
	maxPerAccount = 100
)

// dummyHash égalise le temps de réponse quand le pseudo n'existe pas.
var dummyHash, _ = security.HashPassword("compte-inexistant")

type memberHandler func(*gin.Context, store.Member)

// auth n'appelle le gestionnaire que pour une session valide.
func (s *server) auth(next memberHandler) gin.HandlerFunc {
	return func(c *gin.Context) {
		member, err := s.sessionMember(c, sessionCookie, false)
		if errors.Is(err, store.ErrNotFound) {
			fail(c, http.StatusUnauthorized, "session_expired")
			return
		}
		if err != nil {
			internal(c, err)
			return
		}
		next(c, member)
	}
}

func (s *server) sessionMember(c *gin.Context, cookie string, pending bool) (store.Member, error) {
	token, err := c.Cookie(s.cookieName(c.Request, cookie))
	if err != nil || token == "" {
		return store.Member{}, store.ErrNotFound
	}
	id, err := s.store.SessionMember(security.TokenDigest(token), pending)
	if err != nil {
		return store.Member{}, err
	}
	return s.store.MemberByID(id)
}

// cookieName ajoute le préfixe __Host-, qu'un sous-domaine voisin ne peut pas poser.
func (s *server) cookieName(r *http.Request, name string) string {
	if s.secureCookies(r) {
		return "__Host-" + name
	}
	return name
}

// clientKey regroupe les adresses IPv6 par préfixe /64.
func clientKey(c *gin.Context) string {
	ip, err := netip.ParseAddr(c.ClientIP())
	if err != nil || ip.Unmap().Is4() {
		return c.ClientIP()
	}
	prefix, err := ip.Prefix(64)
	if err != nil {
		return c.ClientIP()
	}
	return prefix.String()
}

func (s *server) setCookie(c *gin.Context, name, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: s.cookieName(c.Request, name), Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.secureCookies(c.Request),
	})
}

func (s *server) openSession(c *gin.Context, memberID int64, cookie string, pending bool, ttl time.Duration) error {
	token, err := security.NewToken()
	if err != nil {
		return err
	}
	if err := s.store.CreateSession(security.TokenDigest(token), memberID, pending, ttl); err != nil {
		return err
	}
	s.setCookie(c, cookie, token, int(ttl.Seconds()))
	return nil
}

func (s *server) closeSession(c *gin.Context, cookie string) error {
	token, err := c.Cookie(s.cookieName(c.Request, cookie))
	if err != nil || token == "" {
		return nil
	}
	s.setCookie(c, cookie, "", -1)
	return s.store.DeleteSession(security.TokenDigest(token))
}

// allow consomme une tentative et répond lui-même en cas de refus.
func (s *server) allow(c *gin.Context, key, action string, limit int, window time.Duration) bool {
	ok, err := s.store.TakeAttempt(key, action, limit, window)
	if err != nil {
		internal(c, err)
		return false
	}
	if !ok {
		fail(c, http.StatusTooManyRequests, "too_many")
	}
	return ok
}

func memberKey(id int64) string { return "member_" + strconv.FormatInt(id, 10) }

// checkPassword confirme le mot de passe d'un membre connecté, avec limite.
func (s *server) checkPassword(c *gin.Context, m store.Member, password, message string) bool {
	key := memberKey(m.ID)
	if !s.allow(c, key, "password", maxAttempts, attemptWindow) {
		return false
	}
	if !security.VerifyPassword(password, m.Password) {
		fail(c, http.StatusBadRequest, message)
		return false
	}
	if err := s.store.ClearAttempts(key, "password"); err != nil {
		internal(c, err)
		return false
	}
	return true
}

func (s *server) register(c *gin.Context) {
	username := strings.TrimSpace(c.PostForm("username"))
	password := c.PostForm("password")
	display := strings.TrimSpace(c.PostForm("display_name"))
	if display == "" {
		display = username
	}
	if !security.ValidUsername(username) || len(password) < 8 || len(password) > security.MaxPassword || tooLong(display, maxName) {
		fail(c, http.StatusBadRequest, "bad_credentials_format")
		return
	}
	// La preuve d'abord : une requête sans elle ne doit pas entamer le quota.
	if s.captchaRequired(c.Request) && !s.captcha.verify(c.PostForm("altcha")) {
		fail(c, http.StatusUnprocessableEntity, "captcha")
		return
	}
	if !s.allow(c, "register_ip_"+clientKey(c), "register", maxAttempts, time.Hour) {
		return
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		internal(c, err)
		return
	}
	id, err := s.store.CreateMember(username, hash, display)
	if errors.Is(err, store.ErrTaken) {
		fail(c, http.StatusBadRequest, "username_taken")
		return
	}
	if err == nil {
		err = errors.Join(s.closeSession(c, sessionCookie), s.closeSession(c, pendingCookie))
	}
	if err == nil {
		err = s.openSession(c, id, sessionCookie, false, sessionTTL)
	}
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"ok": true})
}

func (s *server) login(c *gin.Context) {
	username := strings.TrimSpace(c.PostForm("username"))
	// Un plafond global par adresse, jamais remis à zéro, empêche qu'une
	// connexion réussie sur un autre compte ne relance les essais.
	account := security.TokenDigest(strings.ToLower(username))
	address := "login_ip_" + clientKey(c)
	key := "login_" + clientKey(c) + "_" + account
	if !s.allow(c, key, "login", maxAttempts, attemptWindow) ||
		!s.allow(c, address, "login_ip", maxPerAddress, attemptWindow) ||
		!s.allow(c, "login_account_"+account, "login_account", maxPerAccount, attemptWindow) {
		return
	}
	member, err := s.store.MemberByUsername(username)
	if errors.Is(err, store.ErrNotFound) {
		member.Password = dummyHash
	} else if err != nil {
		internal(c, err)
		return
	}
	if !security.VerifyPassword(c.PostForm("password"), member.Password) || member.ID == 0 {
		fail(c, http.StatusUnauthorized, "bad_login")
		return
	}
	// Seuls les échecs pèsent sur les compteurs partagés.
	if err := errors.Join(s.store.ClearAttempts(key, "login"), s.store.RefundAttempt(address, "login_ip"),
		s.store.RefundAttempt("login_account_"+account, "login_account")); err != nil {
		internal(c, err)
		return
	}
	s.finishLogin(c, member)
}

func (s *server) finishLogin(c *gin.Context, member store.Member) {
	if err := s.closeSession(c, sessionCookie); err != nil {
		internal(c, err)
		return
	}
	if member.TOTPEnabled == 1 {
		if err := s.openSession(c, member.ID, pendingCookie, true, pendingTTL); err != nil {
			internal(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"need_totp": true})
		return
	}
	done(c, s.openSession(c, member.ID, sessionCookie, false, sessionTTL))
}

// verifyTOTP n'identifie le membre que par la session ouverte après le mot de passe.
func (s *server) verifyTOTP(c *gin.Context) {
	member, err := s.sessionMember(c, pendingCookie, true)
	if errors.Is(err, store.ErrNotFound) {
		fail(c, http.StatusUnauthorized, "totp_expired")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	if member.TOTPEnabled != 1 {
		fail(c, http.StatusUnauthorized, "totp_expired")
		return
	}
	if !s.consumeTOTP(c, member) {
		return
	}
	if err := s.closeSession(c, pendingCookie); err != nil {
		internal(c, err)
		return
	}
	done(c, s.openSession(c, member.ID, sessionCookie, false, sessionTTL))
}

// consumeTOTP vérifie un code à usage unique, avec limite de tentatives.
func (s *server) consumeTOTP(c *gin.Context, m store.Member) bool {
	key := memberKey(m.ID)
	if !s.allow(c, key, "totp", maxAttempts, attemptWindow) {
		return false
	}
	step, valid := security.VerifyTOTP(m.TOTPSecret, c.PostForm("totp_code"), time.Now())
	if valid {
		fresh, err := s.store.UseTOTPStep(m.ID, step)
		if err != nil {
			internal(c, err)
			return false
		}
		valid = fresh
	}
	if !valid {
		fail(c, http.StatusUnauthorized, "bad_code")
		return false
	}
	if err := s.store.ClearAttempts(key, "totp"); err != nil {
		internal(c, err)
		return false
	}
	return true
}

func (s *server) logout(c *gin.Context) {
	err := s.closeSession(c, sessionCookie)
	if err == nil {
		err = s.closeSession(c, pendingCookie)
	}
	done(c, err)
}
