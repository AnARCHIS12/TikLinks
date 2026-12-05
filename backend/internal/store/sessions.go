package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// CreateSession enregistre une session et purge les sessions expirées.
func (s *Store) CreateSession(digest string, memberID int64, pending bool, ttl time.Duration) error {
	now := time.Now()
	if err := s.exec("DELETE FROM web_sessions WHERE expires_at <= ?", now.Unix()); err != nil {
		return err
	}
	return s.exec("INSERT INTO web_sessions (token_digest, member_id, pending_totp, expires_at) VALUES (?,?,?,?)",
		digest, memberID, pending, now.Add(ttl).Unix())
}

// SessionMember retourne le membre d'une session valide du type demandé.
func (s *Store) SessionMember(digest string, pending bool) (int64, error) {
	var id int64
	err := s.db.QueryRow(`SELECT member_id FROM web_sessions
		WHERE token_digest=? AND pending_totp=? AND expires_at > ?`, digest, pending, time.Now().Unix()).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("lecture de session : %w", err)
	}
	return id, nil
}

// DeleteSession invalide une session.
func (s *Store) DeleteSession(digest string) error {
	return s.exec("DELETE FROM web_sessions WHERE token_digest=?", digest)
}

// DeleteMemberSessions invalide toutes les sessions d'un membre.
func (s *Store) DeleteMemberSessions(memberID int64) error {
	return s.exec("DELETE FROM web_sessions WHERE member_id=?", memberID)
}

// TakeAttempt compte et enregistre une tentative dans une même transaction ;
// faux si la limite de la fenêtre est atteinte.
func (s *Store) TakeAttempt(key, action string, limit int, window time.Duration) (bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return false, fmt.Errorf("limitation de débit : %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now()
	if _, err := tx.Exec("DELETE FROM rate_limits WHERE attempted_at < ?", now.Add(-24*time.Hour).Unix()); err != nil {
		return false, fmt.Errorf("purge des tentatives : %w", err)
	}
	var count int
	err = tx.QueryRow("SELECT COUNT(*) FROM rate_limits WHERE key=? AND action=? AND attempted_at >= ?",
		key, action, now.Add(-window).Unix()).Scan(&count)
	if err != nil || count >= limit {
		return false, err
	}
	if _, err := tx.Exec("INSERT INTO rate_limits (key, action, attempted_at) VALUES (?,?,?)", key, action, now.Unix()); err != nil {
		return false, fmt.Errorf("enregistrement d'une tentative : %w", err)
	}
	return true, tx.Commit()
}

// ClearAttempts efface le compteur après une réussite.
func (s *Store) ClearAttempts(key, action string) error {
	return s.exec("DELETE FROM rate_limits WHERE key=? AND action=?", key, action)
}

// RefundAttempt retire la tentative la plus récente d'un compteur partagé.
func (s *Store) RefundAttempt(key, action string) error {
	return s.exec(`DELETE FROM rate_limits WHERE id = (SELECT id FROM rate_limits
		WHERE key=? AND action=? ORDER BY id DESC LIMIT 1)`, key, action)
}

// DeleteOtherSessions ferme toutes les sessions d'un membre sauf une.
func (s *Store) DeleteOtherSessions(memberID int64, keep string) error {
	return s.exec("DELETE FROM web_sessions WHERE member_id=? AND token_digest<>?", memberID, keep)
}
