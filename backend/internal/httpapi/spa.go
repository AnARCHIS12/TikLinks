package httpapi

import (
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"strings"

	"tiklinks/internal/store"

	"github.com/gin-gonic/gin"
)

// legacyTarget traduit les adresses de la version PHP.
func legacyTarget(q url.Values) string {
	if user := q.Get("u"); user != "" {
		return "/u/" + url.PathEscape(user)
	}
	switch action := q.Get("action"); action {
	case "admin", "login", "register", "totp":
		return "/" + action
	}
	return ""
}

// spa sert les fichiers compilés, sinon la page d'entrée de l'application.
func (s *server) spa(c *gin.Context) {
	path := c.Request.URL.Path
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead || strings.HasPrefix(path, "/api/") {
		fail(c, http.StatusNotFound, "Introuvable.")
		return
	}
	if path == "/" || path == "/index.php" {
		if target := legacyTarget(c.Request.URL.Query()); target != "" {
			c.Redirect(http.StatusFound, target)
			return
		}
	}
	name := strings.TrimPrefix(path, "/")
	if info, err := fs.Stat(s.cfg.Web, name); err == nil && !info.IsDir() && name != "index.html" {
		http.ServeFileFS(c.Writer, c.Request, s.cfg.Web, name)
		return
	}
	index, err := fs.ReadFile(s.cfg.Web, "index.html")
	if err != nil {
		internal(c, err)
		return
	}
	c.Data(s.pageStatus(path), "text/html; charset=utf-8", index)
}

func (s *server) pageStatus(path string) int {
	if user, ok := strings.CutPrefix(path, "/u/"); ok {
		if _, err := s.store.MemberByUsername(strings.TrimSuffix(user, "/")); errors.Is(err, store.ErrNotFound) {
			return http.StatusNotFound
		}
		return http.StatusOK
	}
	switch path {
	case "/", "/index.php", "/register", "/login", "/totp", "/admin":
		return http.StatusOK
	}
	return http.StatusNotFound
}
