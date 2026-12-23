// Commande tiklinks : serveur de pages de liens.
package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tiklinks/internal/httpapi"
	"tiklinks/internal/store"
	"tiklinks/web"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}
	path, err := databasePath()
	if err != nil {
		return err
	}
	if absolute, err := filepath.Abs(path); err == nil {
		path = absolute
	}
	log.Printf("base utilisée : %s", path)
	db, err := store.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	dist, err := web.Dist()
	if err != nil {
		return err
	}
	site, err := siteURL(os.Getenv("TIKLINKS_SITE_URL"))
	if err != nil {
		return err
	}
	handler, err := httpapi.New(db, httpapi.Config{
		Web: dist, Assets: assetsDir(), SiteURL: site,
		TrustedProxies: list(os.Getenv("TIKLINKS_TRUSTED_PROXIES")),
		CaptchaOff:     os.Getenv("TIKLINKS_CAPTCHA") == "off",
	})
	if err != nil {
		return err
	}
	address := os.Getenv("TIKLINKS_BIND") + ":" + env("PORT", "4242")
	server := &http.Server{
		Addr: address, Handler: handler,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute,
	}
	log.Printf("TikLinks écoute sur %s", address)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// siteURL normalise l'adresse publique comme la version PHP.
func siteURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("TIKLINKS_SITE_URL invalide : %q", raw)
	}
	return u.Scheme + "://" + u.Host, nil
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func list(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' })
}

// databasePath suit les mêmes règles que la version PHP.
func databasePath() (string, error) {
	if path := os.Getenv("TIKLINKS_DB_PATH"); path != "" {
		return path, nil
	}
	dir := os.Getenv("TIKLINKS_DATA_DIR")
	if info, err := os.Stat("/data"); dir == "" && err == nil && info.IsDir() {
		dir = "/data"
	}
	if dir == "" {
		found, err := localDataDir()
		if err != nil {
			return "", err
		}
		dir = found
	}
	return filepath.Join(dir, "linkdata.sqlite"), nil
}

// localDataDir reprend les données d'une installation PHP sans Docker, que le
// programme soit lancé depuis la racine du dépôt ou depuis backend/.
func localDataDir() (string, error) {
	var found []string
	for _, dir := range []string{"./tiklinks-data", "../tiklinks-data"} {
		if _, err := os.Stat(filepath.Join(dir, "linkdata.sqlite")); err == nil {
			found = append(found, dir)
		}
	}
	switch len(found) {
	case 0:
		return "./tiklinks-data", nil
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("deux bases trouvées (%s) : choisis avec TIKLINKS_DATA_DIR", strings.Join(found, ", "))
}

// assetsDir trouve les icônes dans l'image (./assets) ou dans le dépôt.
func assetsDir() string {
	if info, err := os.Stat("./assets"); err == nil && info.IsDir() {
		return "./assets"
	}
	return "../assets"
}
