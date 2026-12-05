// Package store gère la base SQLite, au même format que la version PHP.
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// Store encapsule la connexion partagée.
type Store struct{ db *sql.DB }

// schemaVersion doit augmenter à chaque nouvelle migration.
const schemaVersion = 1

const schema = `
CREATE TABLE IF NOT EXISTS members (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT UNIQUE NOT NULL,
	password TEXT NOT NULL,
	tiktok_handle TEXT DEFAULT '',
	display_name TEXT DEFAULT '',
	bio TEXT DEFAULT '',
	avatar_url TEXT DEFAULT '',
	template TEXT DEFAULT 'cyberpunk',
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS links (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	member_id INTEGER NOT NULL,
	title TEXT NOT NULL,
	url TEXT NOT NULL,
	icon TEXT DEFAULT 'fa-solid fa-link',
	sort_order INTEGER DEFAULT 0,
	active INTEGER DEFAULT 1,
	FOREIGN KEY(member_id) REFERENCES members(id)
);
CREATE TABLE IF NOT EXISTS tiktok_videos (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	member_id INTEGER NOT NULL,
	video_url TEXT NOT NULL,
	caption TEXT DEFAULT '',
	thumbnail_url TEXT DEFAULT '',
	sort_order INTEGER DEFAULT 0,
	FOREIGN KEY(member_id) REFERENCES members(id)
);
CREATE TABLE IF NOT EXISTS rate_limits (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	key TEXT NOT NULL,
	action TEXT NOT NULL,
	attempted_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_rate_limits_lookup ON rate_limits (key, action, attempted_at);
CREATE TABLE IF NOT EXISTS web_sessions (
	token_digest TEXT PRIMARY KEY,
	member_id INTEGER NOT NULL,
	pending_totp INTEGER NOT NULL DEFAULT 0,
	expires_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_links_member ON links (member_id, sort_order, id);
CREATE INDEX IF NOT EXISTS idx_videos_member ON tiktok_videos (member_id, sort_order, id);
`

type column struct{ table, name, definition string }

var addedColumns = []column{
	{"members", "custom_bg_color", "TEXT DEFAULT '#101018'"},
	{"members", "custom_card_color", "TEXT DEFAULT '#ffffff'"},
	{"members", "custom_border_color", "TEXT DEFAULT '#111111'"},
	{"members", "custom_text_color", "TEXT DEFAULT '#ffffff'"},
	{"members", "custom_sub_color", "TEXT DEFAULT '#d0d0d0'"},
	{"members", "custom_button_color", "TEXT DEFAULT '#ffffff'"},
	{"members", "custom_button_text_color", "TEXT DEFAULT '#111111'"},
	{"members", "custom_bg_image", "TEXT DEFAULT ''"},
	{"members", "totp_secret", "TEXT DEFAULT ''"},
	{"members", "totp_enabled", "INTEGER DEFAULT 0"},
	{"members", "admin_avatar_url", "TEXT DEFAULT ''"},
	{"members", "totp_last_step", "INTEGER DEFAULT 0"},
	{"tiktok_videos", "thumbnail_url", "TEXT DEFAULT ''"},
}

// Open ouvre la base et applique les migrations additives.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("dossier de données : %w", err)
	}
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL&_busy_timeout=5000&_txlock=immediate")
	if err != nil {
		return nil, fmt.Errorf("ouverture de la base : %w", err)
	}
	s := &Store{db: db}
	if err := s.backupBeforeMigration(path); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

// Close ferme la base.
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("schéma : %w", err)
	}
	for _, c := range addedColumns {
		if err := s.ensureColumn(c); err != nil {
			return err
		}
	}
	if err := s.migrateSocialURL(); err != nil {
		return err
	}
	// PRAGMA n'accepte pas de paramètre ; la valeur est une constante du programme.
	if _, err := s.db.Exec(fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
		return fmt.Errorf("version du schéma : %w", err)
	}
	return nil
}

func (s *Store) hasColumn(table, name string) (bool, error) {
	var count int
	err := s.db.QueryRow("SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?", table, name).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("lecture des colonnes de %s : %w", table, err)
	}
	return count > 0, nil
}

func (s *Store) ensureColumn(c column) error {
	present, err := s.hasColumn(c.table, c.name)
	if err != nil || present {
		return err
	}
	// Les trois fragments proviennent de constantes du programme.
	if _, err := s.db.Exec("ALTER TABLE " + c.table + " ADD COLUMN " + c.name + " " + c.definition); err != nil {
		return fmt.Errorf("ajout de %s.%s : %w", c.table, c.name, err)
	}
	return nil
}

// migrateSocialURL ajoute le lien de profil et le remplit une seule fois à
// partir de l'ancien pseudo TikTok. La colonne d'origine est conservée.
func (s *Store) migrateSocialURL() error {
	present, err := s.hasColumn("members", "social_url")
	if err != nil || present {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("migration du lien de profil : %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, query := range []string{
		"ALTER TABLE members ADD COLUMN social_url TEXT DEFAULT ''",
		`UPDATE members SET social_url = 'https://www.tiktok.com/@' || ltrim(tiktok_handle, '@')
		 WHERE COALESCE(tiktok_handle, '') <> ''`,
	} {
		if _, err := tx.Exec(query); err != nil {
			return fmt.Errorf("migration du lien de profil : %w", err)
		}
	}
	return tx.Commit()
}
