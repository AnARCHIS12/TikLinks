package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	mathrand "math/rand/v2"
	"net/http"
	"sync"
	"time"

	altcha "github.com/altcha-org/altcha-lib-go/v2"
	"github.com/gin-gonic/gin"
)

// Preuve de travail ALTCHA sur l'inscription : une ou deux secondes pour une
// personne, autant à payer pour chaque compte créé par un robot. Aucun tiers.
const (
	captchaCost     = 5000
	captchaMaxCount = 3000
	captchaTTL      = 10 * time.Minute
)

// captcha garde les clés du processus et les preuves déjà utilisées.
type captcha struct {
	challengeKey string
	solutionKey  string

	mu   sync.Mutex
	used map[string]time.Time
}

func newCaptcha() (*captcha, error) {
	raw := make([]byte, 64)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	return &captcha{
		challengeKey: hex.EncodeToString(raw[:32]),
		solutionKey:  hex.EncodeToString(raw[32:]),
		used:         map[string]time.Time{},
	}, nil
}

// claim consomme une preuve ; elle échoue si elle a déjà servi ou expiré.
func (p *captcha) claim(signature string, expires, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	// Revérifié sous le verrou : la purge ci-dessous oublie les preuves expirées.
	if current := time.Now(); current.After(now) {
		now = current
	}
	if !now.Before(expires) {
		return false
	}
	for sig, exp := range p.used {
		if now.After(exp) {
			delete(p.used, sig)
		}
	}
	if _, seen := p.used[signature]; seen {
		return false
	}
	p.used[signature] = expires
	return true
}

func (p *captcha) challenge(now time.Time) (altcha.Challenge, error) {
	// Le compteur ne règle que la quantité de travail ; le secret est le nonce.
	counter := mathrand.IntN(captchaMaxCount)
	expires := now.Add(captchaTTL)
	return altcha.CreateChallenge(altcha.CreateChallengeOptions{
		Algorithm: "PBKDF2/SHA-256", Cost: captchaCost, Counter: &counter,
		DeriveKey: altcha.DeriveKeyPBKDF2(), ExpiresAt: &expires,
		HMACSignatureSecret: p.challengeKey, HMACKeySignatureSecret: p.solutionKey,
	})
}

func (p *captcha) verify(encoded string) bool {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return false
	}
	var payload altcha.Payload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false
	}
	res, err := altcha.VerifySolution(altcha.VerifySolutionOptions{
		Challenge: payload.Challenge, Solution: payload.Solution, DeriveKey: altcha.DeriveKeyPBKDF2(),
		HMACSignatureSecret: p.challengeKey, HMACKeySignatureSecret: p.solutionKey,
	})
	if err != nil || !res.Verified {
		return false
	}
	return p.claim(payload.Challenge.Signature, time.Unix(payload.Challenge.Parameters.ExpiresAt, 0), time.Now())
}

// captchaRequired : le navigateur ne calcule la preuve qu'en HTTPS. Sur une
// installation locale en HTTP simple, l'inscription reste donc sans contrôle.
func (s *server) captchaRequired(r *http.Request) bool {
	return !s.cfg.CaptchaOff && s.secureCookies(r)
}

func (s *server) captchaState(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"required": s.captchaRequired(c.Request)})
}

// captchaChallenge n'a volontairement aucun quota : un défi coûte environ une
// milliseconde et ne laisse aucun état, alors qu'un quota partagé derrière un
// relais non déclaré permettrait à une seule personne de bloquer les autres.
func (s *server) captchaChallenge(c *gin.Context) {
	ch, err := s.captcha.challenge(time.Now())
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, ch)
}
