package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	altcha "github.com/altcha-org/altcha-lib-go/v2"
)

var https = map[string]string{"X-Forwarded-Proto": "https"}

func solve(t *testing.T, base string) string {
	t.Helper()
	res, err := http.Get(base + "/api/challenge")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var ch altcha.Challenge
	if err := json.NewDecoder(res.Body).Decode(&ch); err != nil {
		t.Fatal(err)
	}
	sol, err := altcha.SolveChallenge(altcha.SolveChallengeOptions{Challenge: ch, DeriveKey: altcha.DeriveKeyPBKDF2()})
	if err != nil || sol == nil {
		t.Fatalf("résolution : %v", err)
	}
	raw, _ := json.Marshal(altcha.Payload{Challenge: ch, Solution: *sol})
	return base64.StdEncoding.EncodeToString(raw)
}

func TestInscriptionExigeUnePreuveUniqueEnHTTPS(t *testing.T) {
	base := newServer(t, filepath.Join(t.TempDir(), "db.sqlite"))
	register := func(name, proof string) (int, any) {
		status, body, _ := newClient(t, base).do(http.MethodPost, "/api/register",
			url.Values{"username": {name}, "password": {password}, "altcha": {proof}}, https)
		return status, body["code"]
	}
	if status, code := register("alice", ""); status != http.StatusUnprocessableEntity || code != "captcha" {
		t.Fatalf("sans preuve : %d %v", status, code)
	}
	proof := solve(t, base)
	if status, code := register("alice", proof); status != http.StatusCreated {
		t.Fatalf("preuve valide refusée : %d %v", status, code)
	}
	if _, code := register("bob", proof); code != "captcha" {
		t.Fatalf("preuve réutilisée : %v", code)
	}
}

func TestPreuveExpiree(t *testing.T) {
	p, err := newCaptcha()
	if err != nil {
		t.Fatal(err)
	}
	exp := time.Now().Add(time.Hour)
	if !p.claim("a", exp, exp.Add(-time.Second)) || p.claim("a", exp, exp.Add(time.Microsecond)) {
		t.Fatal("preuve rejouée à l'expiration")
	}
}

func TestRequetesSansPreuveNEntamentPasLeQuota(t *testing.T) {
	base := newServer(t, filepath.Join(t.TempDir(), "db.sqlite"))
	form := url.Values{"username": {"carol"}, "password": {password}}
	for range maxAttempts * 2 {
		newClient(t, base).do(http.MethodPost, "/api/register", form, https)
	}
	form.Set("altcha", solve(t, base))
	if status, body, _ := newClient(t, base).do(http.MethodPost, "/api/register", form, https); status != http.StatusCreated {
		t.Fatalf("quota entamé sans preuve : %d %v", status, body["code"])
	}
}
