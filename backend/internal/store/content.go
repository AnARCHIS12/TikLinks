package store

import (
	"database/sql"
	"errors"
	"fmt"
)

// Link est un lien d'une page.
type Link struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	Icon      string `json:"icon"`
	SortOrder int64  `json:"sort_order"`
	Active    int    `json:"active"`
	// Invalid signale à son propriétaire un lien hérité non publiable.
	Invalid bool `json:"invalid,omitempty"`
}

// Video est une vidéo mise en avant.
type Video struct {
	ID           int64  `json:"id"`
	VideoURL     string `json:"video_url"`
	Caption      string `json:"caption"`
	ThumbnailURL string `json:"thumbnail_url"`
	SortOrder    int64  `json:"sort_order"`
}

func collect[T any](rows *sql.Rows, scan func(*sql.Rows, *T) error) ([]T, error) {
	defer func() { _ = rows.Close() }()
	items := make([]T, 0)
	for rows.Next() {
		var item T
		if err := scan(rows, &item); err != nil {
			return nil, fmt.Errorf("lecture d'une ligne : %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// Links liste les liens d'un membre. CAST tolère les valeurs héritées.
func (s *Store) Links(memberID int64) ([]Link, error) {
	rows, err := s.db.Query(`SELECT id, title, url, COALESCE(icon,''),
		CAST(COALESCE(sort_order,0) AS INTEGER), COALESCE(active,1)
		FROM links WHERE member_id=? ORDER BY sort_order, id`, memberID)
	if err != nil {
		return nil, fmt.Errorf("lecture des liens : %w", err)
	}
	return collect(rows, func(r *sql.Rows, l *Link) error {
		return r.Scan(&l.ID, &l.Title, &l.URL, &l.Icon, &l.SortOrder, &l.Active)
	})
}

// Videos liste les vidéos d'un membre.
func (s *Store) Videos(memberID int64) ([]Video, error) {
	rows, err := s.db.Query(`SELECT id, video_url, COALESCE(caption,''), COALESCE(thumbnail_url,''),
		CAST(COALESCE(sort_order,0) AS INTEGER)
		FROM tiktok_videos WHERE member_id=? ORDER BY sort_order, id`, memberID)
	if err != nil {
		return nil, fmt.Errorf("lecture des vidéos : %w", err)
	}
	return collect(rows, func(r *sql.Rows, v *Video) error {
		return r.Scan(&v.ID, &v.VideoURL, &v.Caption, &v.ThumbnailURL, &v.SortOrder)
	})
}

// ErrFull signale qu'un membre a atteint sa limite.
var ErrFull = errors.New("limite atteinte")

func (s *Store) insertWithin(query string, args ...any) error {
	res, err := s.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("ajout : %w", err)
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(ErrFull, err)
	}
	return nil
}

// AddLink ajoute un lien ; le plafond est vérifié dans la même requête.
func (s *Store) AddLink(memberID int64, l Link, limit int) error {
	return s.insertWithin(`INSERT INTO links (member_id,title,url,icon,sort_order)
		SELECT ?,?,?,?,? WHERE (SELECT COUNT(*) FROM links WHERE member_id=?) < ?`,
		memberID, l.Title, l.URL, l.Icon, l.SortOrder, memberID, limit)
}

// DeleteLink supprime un lien du membre.
func (s *Store) DeleteLink(memberID, id int64) error {
	return s.exec("DELETE FROM links WHERE id=? AND member_id=?", id, memberID)
}

// ToggleLink affiche ou masque un lien du membre.
func (s *Store) ToggleLink(memberID, id int64) error {
	return s.exec("UPDATE links SET active=1-active WHERE id=? AND member_id=?", id, memberID)
}

// AddVideo ajoute une vidéo ; le plafond est vérifié dans la même requête.
func (s *Store) AddVideo(memberID int64, v Video, limit int) error {
	return s.insertWithin(`INSERT INTO tiktok_videos (member_id,video_url,caption,thumbnail_url,sort_order)
		SELECT ?,?,?,?,? WHERE (SELECT COUNT(*) FROM tiktok_videos WHERE member_id=?) < ?`,
		memberID, v.VideoURL, v.Caption, v.ThumbnailURL, v.SortOrder, memberID, limit)
}

// DeleteVideo supprime une vidéo du membre.
func (s *Store) DeleteVideo(memberID, id int64) error {
	return s.exec("DELETE FROM tiktok_videos WHERE id=? AND member_id=?", id, memberID)
}
