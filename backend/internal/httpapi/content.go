package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"tiklinks/internal/security"
	"tiklinks/internal/store"

	"github.com/gin-gonic/gin"
)

const (
	maxName   = 100
	maxBio    = 1000
	maxTitle  = 200
	maxURL    = 2048
	maxLinks  = 200
	maxVideos = 100
)

func tooLong(s string, limit int) bool { return utf8.RuneCountInString(s) > limit }

func (s *server) me(c *gin.Context, m store.Member) {
	links, videos, err := s.content(m.ID)
	if err != nil {
		internal(c, err)
		return
	}
	for i := range links {
		links[i].Invalid = !security.IsLinkURL(links[i].URL)
	}
	body := gin.H{"member": m, "links": links, "videos": videos}
	if m.TOTPEnabled != 1 && m.TOTPSecret != "" {
		setup, err := totpSetup(m)
		if err != nil {
			internal(c, err)
			return
		}
		body["totp_setup"] = setup
	}
	c.JSON(http.StatusOK, body)
}

func (s *server) content(id int64) ([]store.Link, []store.Video, error) {
	links, err := s.store.Links(id)
	if err != nil {
		return nil, nil, err
	}
	videos, err := s.store.Videos(id)
	return links, videos, err
}

func (s *server) publicMember(c *gin.Context) {
	member, err := s.store.MemberByUsername(c.Param("username"))
	if errors.Is(err, store.ErrNotFound) {
		fail(c, http.StatusNotFound, "Page introuvable.")
		return
	}
	var links []store.Link
	var videos []store.Video
	if err == nil {
		links, videos, err = s.content(member.ID)
	}
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"member": publicProfile(member.Profile),
		"links":  publicLinks(links), "videos": publicVideos(videos),
	})
}

func keepIf(value string, valid func(string) bool) string {
	if valid(value) {
		return value
	}
	return ""
}

// Les valeurs héritées de la base sont revalidées avant publication.
func publicProfile(p store.Profile) store.Profile {
	p.SocialURL = keepIf(p.SocialURL, security.IsPublicURL)
	p.AvatarURL = keepIf(p.AvatarURL, security.IsPublicURL)
	p.CustomBGImage = keepIf(p.CustomBGImage, security.IsCSSURL)
	p.Template = security.ValidTemplate(p.Template)
	for _, color := range []*string{&p.CustomBGColor, &p.CustomCardColor, &p.CustomBorderColor,
		&p.CustomTextColor, &p.CustomSubColor, &p.CustomButtonColor, &p.CustomButtonTextColor} {
		*color = security.ValidColor(*color, "")
	}
	return p
}

func publicLinks(links []store.Link) []store.Link {
	out := make([]store.Link, 0, len(links))
	for _, l := range links {
		if l.Active == 1 && security.IsLinkURL(l.URL) {
			l.Icon = security.NormalizeIcon(l.Icon)
			out = append(out, l)
		}
	}
	return out
}

func publicVideos(videos []store.Video) []store.Video {
	out := make([]store.Video, 0, len(videos))
	for _, v := range videos {
		if security.IsPublicURL(v.VideoURL) {
			v.ThumbnailURL = keepIf(v.ThumbnailURL, security.IsPublicURL)
			out = append(out, v)
		}
	}
	return out
}

// field applique la valeur envoyée ; un champ absent conserve l'existant.
func field(c *gin.Context, name string, target *string) {
	if value, ok := c.GetPostForm(name); ok {
		*target = strings.TrimSpace(strings.ReplaceAll(value, "\r\n", "\n"))
	}
}

func profileFromForm(c *gin.Context, p store.Profile) store.Profile {
	field(c, "display_name", &p.DisplayName)
	field(c, "bio", &p.Bio)
	field(c, "social_url", &p.SocialURL)
	field(c, "avatar_url", &p.AvatarURL)
	field(c, "custom_bg_image", &p.CustomBGImage)
	if value, ok := c.GetPostForm("template"); ok {
		p.Template = security.ValidTemplate(value)
	}
	for name, color := range map[string]*string{
		"custom_bg_color": &p.CustomBGColor, "custom_card_color": &p.CustomCardColor,
		"custom_border_color": &p.CustomBorderColor, "custom_text_color": &p.CustomTextColor,
		"custom_sub_color": &p.CustomSubColor, "custom_button_color": &p.CustomButtonColor,
		"custom_button_text_color": &p.CustomButtonTextColor,
	} {
		if value, ok := c.GetPostForm(name); ok {
			*color = security.ValidColor(value, *color)
		}
	}
	return p
}

func normalize(v string) string { return strings.TrimSpace(strings.ReplaceAll(v, "\r\n", "\n")) }

// profileError ne contrôle que les champs modifiés : une valeur héritée
// hors limites, renvoyée telle quelle, ne doit rien bloquer.
func profileError(old, p store.Profile) string {
	bad := func(before, value string, valid func(string) bool) bool {
		return value != normalize(before) && value != "" && (!valid(value) || tooLong(value, maxURL))
	}
	grown := func(before, value string, limit int) bool {
		return value != normalize(before) && tooLong(value, limit)
	}
	switch {
	case grown(old.DisplayName, p.DisplayName, maxName), grown(old.Bio, p.Bio, maxBio):
		return "Nom affiché ou bio trop long."
	case bad(old.SocialURL, p.SocialURL, security.IsPublicURL):
		return "Le lien du profil doit commencer par http:// ou https://."
	case bad(old.AvatarURL, p.AvatarURL, security.IsPublicURL):
		return "L'avatar doit être une URL http(s)."
	case bad(old.CustomBGImage, p.CustomBGImage, security.IsCSSURL):
		return "L'image de fond doit être une URL http(s) valide et sécurisée."
	}
	return ""
}

func (s *server) saveProfile(c *gin.Context, m store.Member) {
	profile := profileFromForm(c, m.Profile)
	if message := profileError(m.Profile, profile); message != "" {
		fail(c, http.StatusBadRequest, message)
		return
	}
	done(c, s.store.SaveProfile(m.ID, profile))
}

func formInt(c *gin.Context, name string) (int64, bool) {
	value, err := strconv.ParseInt(c.PostForm(name), 10, 64)
	if err != nil {
		fail(c, http.StatusBadRequest, "Valeur numérique invalide : "+name+".")
	}
	return value, err == nil
}

func sortOrder(c *gin.Context) (int64, bool) {
	if c.PostForm("sort_order") == "" {
		return 0, true
	}
	return formInt(c, "sort_order")
}

func (s *server) addLink(c *gin.Context, m store.Member) {
	order, ok := sortOrder(c)
	if !ok {
		return
	}
	link := store.Link{
		Title: strings.TrimSpace(c.PostForm("title")), URL: strings.TrimSpace(c.PostForm("url")),
		Icon: security.NormalizeIcon(c.PostForm("icon")), SortOrder: order,
	}
	if link.Title == "" || tooLong(link.Title, maxTitle) {
		fail(c, http.StatusBadRequest, "Titre obligatoire (200 caractères au plus).")
		return
	}
	if !security.IsLinkURL(link.URL) || tooLong(link.URL, maxURL) || tooLong(link.Icon, maxURL) {
		fail(c, http.StatusBadRequest, "URL invalide. Utilise http(s), mailto ou tel.")
		return
	}
	created(c, s.store.AddLink(m.ID, link, maxLinks))
}

// addVideo n'émet aucune requête vers l'adresse fournie.
func (s *server) addVideo(c *gin.Context, m store.Member) {
	order, ok := sortOrder(c)
	if !ok {
		return
	}
	video := store.Video{
		VideoURL: strings.TrimSpace(c.PostForm("video_url")), Caption: strings.TrimSpace(c.PostForm("caption")),
		ThumbnailURL: strings.TrimSpace(c.PostForm("thumbnail_url")), SortOrder: order,
	}
	if !security.IsFreeNetworkVideoURL(video.VideoURL) || tooLong(video.VideoURL, maxURL) {
		fail(c, http.StatusBadRequest, "URL refusée : seules les vidéos de réseaux sociaux libres sont acceptées (PeerTube, Odysee, Mastodon, Pixelfed…).")
		return
	}
	if tooLong(video.Caption, maxTitle) || tooLong(video.ThumbnailURL, maxURL) ||
		(video.ThumbnailURL != "" && !security.IsPublicURL(video.ThumbnailURL)) {
		fail(c, http.StatusBadRequest, "Légende trop longue ou URL de vignette invalide.")
		return
	}
	created(c, s.store.AddVideo(m.ID, video, maxVideos))
}

func created(c *gin.Context, err error) {
	switch {
	case errors.Is(err, store.ErrFull):
		fail(c, http.StatusBadRequest, "Limite atteinte : supprime un élément avant d'en ajouter.")
	case err != nil:
		internal(c, err)
	default:
		c.JSON(http.StatusCreated, gin.H{"ok": true})
	}
}

func (s *server) deleteLink(c *gin.Context, m store.Member) {
	if id, ok := formInt(c, "link_id"); ok {
		done(c, s.store.DeleteLink(m.ID, id))
	}
}

func (s *server) toggleLink(c *gin.Context, m store.Member) {
	if id, ok := formInt(c, "link_id"); ok {
		done(c, s.store.ToggleLink(m.ID, id))
	}
}

func (s *server) deleteVideo(c *gin.Context, m store.Member) {
	if id, ok := formInt(c, "video_id"); ok {
		done(c, s.store.DeleteVideo(m.ID, id))
	}
}
