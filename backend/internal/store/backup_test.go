package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func backups(t *testing.T, path string) []string {
	t.Helper()
	found, err := filepath.Glob(path + ".avant-go-*")
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func open(t *testing.T, path string) {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
}

func phpDatabase(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "linkdata.sqlite")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	_, err = db.Exec(`CREATE TABLE members (id INTEGER PRIMARY KEY, username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL, tiktok_handle TEXT DEFAULT '');
		INSERT INTO members (username, password) VALUES ('satie', 'x')`)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPHPDatabaseIsSavedOnceBeforeMigration(t *testing.T) {
	path := phpDatabase(t)
	open(t, path)
	open(t, path)
	found := backups(t, path)
	if len(found) != 1 {
		t.Fatalf("une sauvegarde attendue, obtenu %v", found)
	}
	info, err := os.Stat(found[0])
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("droits de la sauvegarde : %v %v", info.Mode(), err)
	}
	copyDB, err := sql.Open("sqlite3", found[0])
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = copyDB.Close() }()
	var members, migrated int
	err = copyDB.QueryRow(`SELECT (SELECT COUNT(*) FROM members),
		(SELECT COUNT(*) FROM sqlite_master WHERE name = 'web_sessions')`).Scan(&members, &migrated)
	if err != nil || members != 1 || migrated != 0 {
		t.Fatalf("sauvegarde non conforme : %d %d %v", members, migrated, err)
	}
}

func TestNewDatabaseIsNotSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "linkdata.sqlite")
	open(t, path)
	open(t, path)
	if found := backups(t, path); len(found) != 0 {
		t.Fatalf("aucune sauvegarde attendue : %v", found)
	}
}
