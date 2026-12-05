package store

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/mattn/go-sqlite3"
)

// ErrNotFound signale une ligne absente.
var ErrNotFound = errors.New("introuvable")

// ErrTaken signale un pseudo déjà utilisé.
var ErrTaken = errors.New("pseudo déjà pris")

// Profile contient les champs publiables d'un membre.
type Profile struct {
	Username              string `json:"username"`
	DisplayName           string `json:"display_name"`
	Bio                   string `json:"bio"`
	SocialURL             string `json:"social_url"`
	AvatarURL             string `json:"avatar_url"`
	Template              string `json:"template"`
	CustomBGColor         string `json:"custom_bg_color"`
	CustomCardColor       string `json:"custom_card_color"`
	CustomBorderColor     string `json:"custom_border_color"`
	CustomTextColor       string `json:"custom_text_color"`
	CustomSubColor        string `json:"custom_sub_color"`
	CustomButtonColor     string `json:"custom_button_color"`
	CustomButtonTextColor string `json:"custom_button_text_color"`
	CustomBGImage         string `json:"custom_bg_image"`
}

// Member ajoute les données privées. Les secrets ne sont jamais sérialisés.
type Member struct {
	Profile
	ID             int64  `json:"id"`
	AdminAvatarURL string `json:"admin_avatar_url"`
	TOTPEnabled    int    `json:"totp_enabled"`
	Password       string `json:"-"`
	TOTPSecret     string `json:"-"`
}

const memberColumns = `id, username, password, COALESCE(display_name,''), COALESCE(bio,''),
	COALESCE(social_url,''), COALESCE(avatar_url,''), COALESCE(template,''),
	COALESCE(custom_bg_color,''), COALESCE(custom_card_color,''), COALESCE(custom_border_color,''),
	COALESCE(custom_text_color,''), COALESCE(custom_sub_color,''), COALESCE(custom_button_color,''),
	COALESCE(custom_button_text_color,''), COALESCE(custom_bg_image,''),
	COALESCE(totp_secret,''), COALESCE(totp_enabled,0), COALESCE(admin_avatar_url,'')`

func (s *Store) member(where string, arg any) (Member, error) {
	var m Member
	err := s.db.QueryRow("SELECT "+memberColumns+" FROM members WHERE "+where, arg).Scan(
		&m.ID, &m.Username, &m.Password, &m.DisplayName, &m.Bio,
		&m.SocialURL, &m.AvatarURL, &m.Template,
		&m.CustomBGColor, &m.CustomCardColor, &m.CustomBorderColor,
		&m.CustomTextColor, &m.CustomSubColor, &m.CustomButtonColor,
		&m.CustomButtonTextColor, &m.CustomBGImage,
		&m.TOTPSecret, &m.TOTPEnabled, &m.AdminAvatarURL)
	if errors.Is(err, sql.ErrNoRows) {
		return m, ErrNotFound
	}
	if err != nil {
		return m, fmt.Errorf("lecture d'un membre : %w", err)
	}
	return m, nil
}

// MemberByID charge un membre.
func (s *Store) MemberByID(id int64) (Member, error) { return s.member("id = ?", id) }

// MemberByUsername charge un membre par son pseudo.
func (s *Store) MemberByUsername(name string) (Member, error) { return s.member("username = ?", name) }

// CreateMember inscrit un membre.
func (s *Store) CreateMember(username, hash, displayName string) (int64, error) {
	res, err := s.db.Exec("INSERT INTO members (username, password, display_name) VALUES (?, ?, ?)",
		username, hash, displayName)
	var sqliteErr sqlite3.Error
	if errors.As(err, &sqliteErr) && sqliteErr.Code == sqlite3.ErrConstraint {
		return 0, ErrTaken
	}
	if err != nil {
		return 0, fmt.Errorf("inscription : %w", err)
	}
	return res.LastInsertId()
}

// SaveProfile enregistre les champs modifiables du profil.
func (s *Store) SaveProfile(id int64, p Profile) error {
	return s.exec(`UPDATE members SET display_name=?, bio=?, social_url=?, avatar_url=?, template=?,
		custom_bg_color=?, custom_card_color=?, custom_border_color=?, custom_text_color=?,
		custom_sub_color=?, custom_button_color=?, custom_button_text_color=?, custom_bg_image=?
		WHERE id=?`,
		p.DisplayName, p.Bio, p.SocialURL, p.AvatarURL, p.Template,
		p.CustomBGColor, p.CustomCardColor, p.CustomBorderColor, p.CustomTextColor,
		p.CustomSubColor, p.CustomButtonColor, p.CustomButtonTextColor, p.CustomBGImage, id)
}

// SetAdminAvatar enregistre la photo de l'espace d'administration.
func (s *Store) SetAdminAvatar(id int64, url string) error {
	return s.exec("UPDATE members SET admin_avatar_url=? WHERE id=?", url, id)
}

// SetPassword remplace le hachage du mot de passe.
func (s *Store) SetPassword(id int64, hash string) error {
	return s.exec("UPDATE members SET password=? WHERE id=?", hash, id)
}

// SetTOTP remplace le secret et l'état de la double authentification.
func (s *Store) SetTOTP(id int64, secret string, enabled bool) error {
	return s.exec("UPDATE members SET totp_secret=?, totp_enabled=?, totp_last_step=0 WHERE id=?",
		secret, enabled, id)
}

// UseTOTPStep consomme un pas de temps ; faux s'il a déjà servi.
func (s *Store) UseTOTPStep(id, step int64) (bool, error) {
	res, err := s.db.Exec("UPDATE members SET totp_last_step=? WHERE id=? AND COALESCE(totp_last_step,0) < ?",
		step, id, step)
	if err != nil {
		return false, fmt.Errorf("consommation du code TOTP : %w", err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (s *Store) exec(query string, args ...any) error {
	if _, err := s.db.Exec(query, args...); err != nil {
		return fmt.Errorf("écriture en base : %w", err)
	}
	return nil
}

// EnableTOTP active la double authentification seulement si la clé vérifiée
// est toujours celle enregistrée ; faux sinon.
func (s *Store) EnableTOTP(id int64, secret string) (bool, error) {
	res, err := s.db.Exec("UPDATE members SET totp_enabled=1 WHERE id=? AND totp_secret=? AND totp_secret<>''",
		id, secret)
	if err != nil {
		return false, fmt.Errorf("activation de la 2FA : %w", err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
