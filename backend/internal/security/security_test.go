package security

import (
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func TestPasswords(t *testing.T) {
	long := strings.Repeat("a", MaxPassword)
	for _, password := range []string{"motdepasse-test", long} {
		hash, err := HashPassword(password)
		if err != nil || !strings.HasPrefix(hash, "$2") || !VerifyPassword(password, hash) || VerifyPassword("x"+password, hash) {
			t.Fatalf("hachage incorrect pour %d octets : %v", len(password), err)
		}
	}
	if _, err := HashPassword(long + "x"); err == nil {
		t.Fatal("un mot de passe trop long doit être refusé")
	}
	// PHP tronque à 72 octets et préfixe en $2y$.
	raw, _ := bcrypt.GenerateFromPassword([]byte(long), bcrypt.MinCost)
	if !VerifyPassword(long+"ignoré", "$2y$"+string(raw)[4:]) {
		t.Fatal("hachage PHP refusé")
	}
}

func TestTOTPReferenceVector(t *testing.T) {
	// RFC 6238, secret « 12345678901234567890 », T=59 s.
	code, err := TOTPCode("GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", 1)
	if err != nil || code != "287082" {
		t.Fatalf("code = %q, %v", code, err)
	}
	if _, ok := VerifyTOTP("GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", code, time.Unix(59, 0)); !ok {
		t.Fatal("code valide refusé")
	}
	if _, ok := VerifyTOTP("", "000000", time.Now()); ok {
		t.Fatal("un secret vide ne doit rien valider")
	}
}

func TestURLs(t *testing.T) {
	for _, bad := range []string{"javascript:alert(1)", "data:text/html,x", "https:", "http:alert(1)", "//evil.example", ""} {
		if IsLinkURL(bad) || IsPublicURL(bad) {
			t.Errorf("accepté à tort : %q", bad)
		}
	}
	for _, good := range []string{"https://example.org", "mailto:a@example.org", "tel:+33100000000"} {
		if !IsLinkURL(good) {
			t.Errorf("refusé à tort : %q", good)
		}
	}
	if IsCSSURL(`https://example.org/a.png");x`) {
		t.Error("injection CSS acceptée")
	}
}

func TestFreeNetworkVideos(t *testing.T) {
	if !IsFreeNetworkVideoURL("https://framatube.org/w/abc") {
		t.Error("PeerTube refusé")
	}
	for _, bad := range []string{"https://youtube.com./@a", "https://www.tiktok.com/@a/video/1", "https://youtube.com/@a", "javascript:alert(1)"} {
		if IsFreeNetworkVideoURL(bad) {
			t.Errorf("accepté à tort : %q", bad)
		}
	}
}

func TestNormalizeIconNetworks(t *testing.T) {
	const known = "assets/icons/net/bluesky.svg"
	if got := NormalizeIcon(known); got != known {
		t.Fatalf("logo connu refusé : %q", got)
	}
	for _, bad := range []string{"assets/icons/net/inconnu.svg", "assets/icons/net/../militant.svg"} {
		if got := NormalizeIcon(bad); got != defaultIcon {
			t.Fatalf("%q accepté : %q", bad, got)
		}
	}
}
