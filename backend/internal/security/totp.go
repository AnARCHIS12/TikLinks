package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

var secretEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewTOTPSecret génère un secret de 160 bits (32 caractères base32).
func NewTOTPSecret() (string, error) {
	b := make([]byte, 20)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("génération du secret TOTP : %w", err)
	}
	return secretEncoding.EncodeToString(b), nil
}

// TOTPCode calcule le code d'un pas de temps donné.
func TOTPCode(secret string, step int64) (string, error) {
	key, err := secretEncoding.DecodeString(strings.TrimRight(strings.ToUpper(secret), "="))
	if err != nil || len(key) == 0 {
		return "", fmt.Errorf("secret TOTP invalide")
	}
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(step))
	mac := hmac.New(sha1.New, key)
	mac.Write(buf)
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1000000), nil
}

// VerifyTOTP accepte une dérive d'un pas et retourne le pas reconnu, afin que
// l'appelant puisse refuser sa réutilisation.
func VerifyTOTP(secret, code string, now time.Time) (int64, bool) {
	code = strings.TrimSpace(code)
	current := now.Unix() / 30
	for step := current - 1; step <= current+1; step++ {
		expected, err := TOTPCode(secret, step)
		if err != nil {
			return 0, false
		}
		if subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

// OTPAuthURI construit l'adresse lue par les applications TOTP.
func OTPAuthURI(username, secret string) string {
	query := url.Values{}
	query.Set("secret", secret)
	query.Set("issuer", "TikLinks")
	query.Set("algorithm", "SHA1")
	query.Set("digits", "6")
	query.Set("period", "30")
	return "otpauth://totp/" + url.PathEscape("TikLinks:"+username) + "?" + query.Encode()
}
