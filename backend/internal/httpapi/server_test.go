package httpapi

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"tiklinks/internal/security"
	"tiklinks/internal/store"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const password = "motdepasse-test"

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func newServer(t *testing.T, path string) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(db, Config{
		Web:    fstest.MapFS{"index.html": {Data: []byte("<div id=app></div>")}},
		Assets: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(func() { srv.Close(); _ = db.Close() })
	return srv.URL
}

func newClient(t *testing.T, base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: base, http: &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c *client) do(method, path string, form url.Values, headers map[string]string) (int, map[string]any, *http.Response) {
	c.t.Helper()
	req, _ := http.NewRequest(method, c.base+path, strings.NewReader(form.Encode()))
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set(csrfHeader, "1")
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	body := map[string]any{}
	if strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(raw, &body); err != nil {
			c.t.Fatal(err)
		}
	}
	return res.StatusCode, body, res
}

func (c *client) post(path string, pairs ...string) (int, map[string]any) {
	c.t.Helper()
	form := url.Values{}
	for i := 0; i < len(pairs); i += 2 {
		form.Set(pairs[i], pairs[i+1])
	}
	status, body, _ := c.do(http.MethodPost, path, form, nil)
	return status, body
}

func (c *client) get(path string) (int, map[string]any) {
	c.t.Helper()
	status, body, _ := c.do(http.MethodGet, path, nil, nil)
	return status, body
}

func (c *client) want(status int, path string, pairs ...string) map[string]any {
	c.t.Helper()
	got, body := c.post(path, pairs...)
	if got != status {
		c.t.Fatalf("%s : %d au lieu de %d (%v)", path, got, status, body)
	}
	return body
}

func registered(t *testing.T) (*client, string) {
	base := newServer(t, filepath.Join(t.TempDir(), "db.sqlite"))
	c := newClient(t, base)
	c.want(201, "/api/register", "username", "alice", "password", password, "display_name", "Alice")
	return c, base
}

func code(t *testing.T, secret string, offset int64) string {
	value, err := security.TOTPCode(secret, time.Now().Unix()/30+offset)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func TestTOTPSecretNeverPublicAndLoginNeedsPassword(t *testing.T) {
	c, base := registered(t)
	secret := c.want(200, "/api/generate_totp")["secret"].(string)
	c.want(400, "/api/enable_totp", "totp_code", code(t, secret, -1), "password", "faux-mot-de-passe")
	stolen := newClient(t, base)
	stolen.want(200, "/api/login", "username", "alice", "password", password)
	c.want(200, "/api/enable_totp", "totp_code", code(t, secret, -1), "password", password)
	if status, _ := stolen.get("/api/me"); status != 401 {
		t.Fatal("les autres sessions doivent être fermées")
	}

	for _, path := range []string{"/api/public/alice", "/api/me"} {
		_, body := c.get(path)
		raw, _ := json.Marshal(body)
		if strings.Contains(string(raw), secret) || strings.Contains(string(raw), "$2") {
			t.Fatalf("%s divulgue un secret : %s", path, raw)
		}
	}
	attacker := newClient(t, base)
	attacker.want(401, "/api/verify_totp", "member_id", "1", "totp_code", code(t, secret, 0))

	user := newClient(t, base)
	if body := user.want(200, "/api/login", "username", "alice", "password", password); body["need_totp"] != true {
		t.Fatal("la 2FA doit être demandée")
	}
	if status, _ := user.get("/api/me"); status != 401 {
		t.Fatal("pas de session avant le code")
	}
	// Le pas déjà consommé à l'activation est refusé.
	user.want(401, "/api/verify_totp", "totp_code", code(t, secret, -1))
	user.want(200, "/api/verify_totp", "totp_code", code(t, secret, 0))
	if status, _ := user.get("/api/me"); status != 200 {
		t.Fatal("session attendue après le code")
	}
	user.want(400, "/api/generate_totp", "password", "faux-mot-de-passe")
}

func TestRateLimits(t *testing.T) {
	c, base := registered(t)
	for range maxAttempts {
		c.want(401, "/api/login", "username", "alice", "password", "faux-mot-de-passe")
	}
	c.want(429, "/api/login", "username", "alice", "password", password)
	// X-Forwarded-For n'est pas cru sans relais déclaré.
	status, _, _ := newClient(t, base).do(http.MethodPost, "/api/login",
		url.Values{"username": {"alice"}, "password": {password}}, map[string]string{"X-Forwarded-For": "203.0.113.9"})
	if status != 429 {
		t.Fatalf("limite contournée : %d", status)
	}
	for range maxAttempts {
		c.want(400, "/api/disable_totp", "password", "faux-mot-de-passe")
	}
	c.want(429, "/api/disable_totp", "password", password)
}

func TestForeignAndAnonymousWritesAreRefused(t *testing.T) {
	c, base := registered(t)
	form := url.Values{"title": {"x"}, "url": {"https://example.org"}}
	for _, headers := range []map[string]string{{"Origin": "https://evil.example"}, {csrfHeader: ""}} {
		if status, _, _ := c.do(http.MethodPost, "/api/add_link", form, headers); status != 403 {
			t.Fatalf("écriture intersite acceptée : %d", status)
		}
	}
	forged := newClient(t, base)
	status, _, _ := forged.do(http.MethodPost, "/api/add_link", form, map[string]string{"Cookie": sessionCookie + "=bidon"})
	if status != 401 {
		t.Fatalf("session inventée acceptée : %d", status)
	}
}

func TestCookieAttributes(t *testing.T) {
	base := newServer(t, filepath.Join(t.TempDir(), "db.sqlite"))
	_, _, res := newClient(t, base).do(http.MethodPost, "/api/register",
		url.Values{"username": {"bob"}, "password": {password}, "altcha": {solve(t, base)}}, https)
	cookie := res.Header.Get("Set-Cookie")
	for _, flag := range []string{"__Host-", "HttpOnly", "Secure", "SameSite=Lax"} {
		if !strings.Contains(cookie, flag) {
			t.Errorf("attribut %s absent : %s", flag, cookie)
		}
	}
}

func TestValidationAndPartialSave(t *testing.T) {
	c, _ := registered(t)
	c.want(400, "/api/register", "username", "a b<>", "password", password)
	c.want(400, "/api/add_link", "title", "x", "url", "javascript:alert(1)")
	c.want(400, "/api/add_link", "title", "x", "url", "https://example.org", "sort_order", "abc")
	c.want(400, "/api/save_profile", "avatar_url", "javascript:alert(1)")
	c.want(400, "/api/save_profile", "custom_bg_image", "https://example.org/a)b")
	c.want(200, "/api/save_profile", "template", "custom", "custom_bg_color", "#FF0000")
	c.want(200, "/api/save_profile", "bio", "Salut")
	c.want(200, "/api/save_admin_photo", "admin_avatar_url", "https://example.org/p.png")
	_, body := c.get("/api/me")
	member := body["member"].(map[string]any)
	for key, want := range map[string]string{"display_name": "Alice", "template": "custom",
		"custom_bg_color": "#ff0000", "bio": "Salut", "admin_avatar_url": "https://example.org/p.png"} {
		if member[key] != want {
			t.Errorf("%s = %v, attendu %s", key, member[key], want)
		}
	}
}

func TestContentBelongsToOwner(t *testing.T) {
	c, base := registered(t)
	c.want(201, "/api/add_link", "title", "Site", "url", "https://example.org")
	c.want(201, "/api/add_video", "video_url", "https://framatube.org/w/abc")
	other := newClient(t, base)
	other.want(201, "/api/register", "username", "mallory", "password", password)
	other.want(200, "/api/delete_link", "link_id", "1")
	other.want(200, "/api/delete_video", "video_id", "1")
	_, body := c.get("/api/me")
	if len(body["links"].([]any)) != 1 || len(body["videos"].([]any)) != 1 {
		t.Fatal("un tiers a supprimé le contenu")
	}
	c.want(200, "/api/toggle_link", "link_id", "1")
	_, public := c.get("/api/public/alice")
	if len(public["links"].([]any)) != 0 {
		t.Fatal("lien masqué publié")
	}
}

func TestPasswordChangeEndsOtherSessions(t *testing.T) {
	c, base := registered(t)
	other := newClient(t, base)
	other.want(200, "/api/login", "username", "alice", "password", password)
	c.want(200, "/api/change_password", "current_password", password,
		"new_password", "nouveau-secret-test", "confirm_password", "nouveau-secret-test")
	if status, _ := other.get("/api/me"); status != 401 {
		t.Fatal("l'autre session doit être fermée")
	}
	if status, _ := c.get("/api/me"); status != 200 {
		t.Fatal("la session courante doit rester ouverte")
	}
	c.want(200, "/api/logout")
	if status, _ := c.get("/api/me"); status != 401 {
		t.Fatal("déconnexion sans effet")
	}
}

// phpDatabase reproduit une base créée par la version PHP.
func phpDatabase(t *testing.T) string {
	path := filepath.Join(t.TempDir(), "php.sqlite")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	raw, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	for _, query := range []string{
		`CREATE TABLE members (id INTEGER PRIMARY KEY AUTOINCREMENT, username TEXT UNIQUE NOT NULL,
		 password TEXT NOT NULL, tiktok_handle TEXT DEFAULT '', display_name TEXT DEFAULT '', bio TEXT DEFAULT '',
		 avatar_url TEXT DEFAULT '', template TEXT DEFAULT 'cyberpunk', created_at DATETIME DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE links (id INTEGER PRIMARY KEY AUTOINCREMENT, member_id INTEGER NOT NULL, title TEXT NOT NULL,
		 url TEXT NOT NULL, icon TEXT, sort_order INTEGER DEFAULT 0, active INTEGER DEFAULT 1)`,
		`CREATE TABLE tiktok_videos (id INTEGER PRIMARY KEY AUTOINCREMENT, member_id INTEGER NOT NULL,
		 video_url TEXT NOT NULL, caption TEXT DEFAULT '', sort_order INTEGER DEFAULT 0)`,
		`INSERT INTO members (username, password, tiktok_handle) VALUES ('bob', '$2y$` + string(raw)[4:] + `', 'bobtok')`,
		`INSERT INTO links (member_id, title, url, icon, sort_order) VALUES (1, 'Ancien', 'https://example.org', NULL, '')`,
		`INSERT INTO tiktok_videos (member_id, video_url) VALUES (1, 'https://www.tiktok.com/@bobtok/video/1')`,
	} {
		if _, err := db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func TestPHPDatabaseStaysUsable(t *testing.T) {
	path := phpDatabase(t)
	c := newClient(t, newServer(t, path))
	c.want(200, "/api/login", "username", "bob", "password", password)
	status, body := c.get("/api/public/bob")
	if status != 200 || len(body["links"].([]any)) != 1 || len(body["videos"].([]any)) != 1 {
		t.Fatalf("contenu hérité perdu : %d %v", status, body)
	}
	if got := body["member"].(map[string]any)["social_url"]; got != "https://www.tiktok.com/@bobtok" {
		t.Fatalf("lien de profil = %v", got)
	}
	// Une seconde ouverture ne réécrit pas le lien modifié.
	c.want(200, "/api/save_profile", "social_url", "")
	_, again := newClient(t, newServer(t, path)).get("/api/public/bob")
	if again["member"].(map[string]any)["social_url"] != "" {
		t.Fatal("migration rejouée")
	}
}

func TestPagesAndLegacyAddresses(t *testing.T) {
	c, _ := registered(t)
	for path, status := range map[string]int{"/": 200, "/admin": 200, "/u/alice": 200, "/u/nobody": 404, "/x": 404, "/api/x": 404} {
		if got, _ := c.get(path); got != status {
			t.Errorf("%s : %d", path, got)
		}
	}
	for path, target := range map[string]string{"/?u=alice": "/u/alice", "/index.php?action=login": "/login",
		"/?u=//evil.example": "/u/%2F%2Fevil.example"} {
		_, _, res := c.do(http.MethodGet, path, nil, nil)
		if res.StatusCode != 302 || res.Header.Get("Location") != target {
			t.Errorf("%s : %d %s", path, res.StatusCode, res.Header.Get("Location"))
		}
	}
}

func TestSuccessfulLoginsDoNotExhaustSharedLimit(t *testing.T) {
	_, base := registered(t)
	for range maxPerAddress + 1 {
		newClient(t, base).want(200, "/api/login", "username", "alice", "password", password)
	}
}

func TestLegacyValuesDoNotBlockSaving(t *testing.T) {
	path := phpDatabase(t)
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("é", maxBio+1)
	if _, err := db.Exec("UPDATE members SET bio=?, avatar_url='ancien'", long+"\r\nfin"); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	c := newClient(t, newServer(t, path))
	c.want(200, "/api/login", "username", "bob", "password", password)
	c.want(200, "/api/save_profile", "bio", long+"\r\nfin", "avatar_url", "ancien", "display_name", "Bob")
	c.want(400, "/api/save_profile", "bio", long+long)
}

func TestLinkLimitHoldsUnderConcurrency(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var group sync.WaitGroup
	for range 20 {
		group.Go(func() {
			err := db.AddLink(1, store.Link{Title: "x", URL: "https://example.org"}, 3)
			if err != nil && !errors.Is(err, store.ErrFull) {
				t.Error(err)
			}
		})
	}
	group.Wait()
	if links, _ := db.Links(1); len(links) != 3 {
		t.Fatalf("%d liens au lieu de 3", len(links))
	}
}

// Chaque code envoyé par fail doit avoir un texte de repli.
func TestErrorCodesHaveMessages(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	pattern := regexp.MustCompile(`(?:fail\(c, http\.Status\w+, |checkPassword\(c, m, c\.PostForm\("\w+"\), |return )"([a-z_]+)"(?:\n|\))`)
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") || file == "spa.go" {
			continue
		}
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range pattern.FindAllStringSubmatch(string(source), -1) {
			if errorMessages[match[1]] == "" {
				t.Errorf("%s : code sans message %q", file, match[1])
			}
		}
	}
}

func TestAntiIndexing(t *testing.T) {
	base := newServer(t, filepath.Join(t.TempDir(), "db.sqlite"))
	res, err := http.Get(base + "/robots.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("/robots.txt : %d au lieu de 200", res.StatusCode)
	}
	if got := string(body); got != "User-agent: *\nDisallow: /\n" {
		t.Fatalf("/robots.txt : contenu inattendu %q", got)
	}
	if got := res.Header.Get("X-Robots-Tag"); got != "noindex, nofollow, noarchive, nosnippet" {
		t.Fatalf("X-Robots-Tag : %q inattendu", got)
	}
	if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("Content-Type : %q inattendu", ct)
	}
	home, err := http.Get(base + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = home.Body.Close() }()
	if got := home.Header.Get("X-Robots-Tag"); got != "noindex, nofollow, noarchive, nosnippet" {
		t.Fatalf("X-Robots-Tag sur / : %q inattendu", got)
	}
}
