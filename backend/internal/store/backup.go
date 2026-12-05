package store

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

// backupBeforeMigration copie une base issue de la version PHP avant d'y toucher.
// PHP ne renseigne jamais user_version : toute montée de schemaVersion déclenche une copie.
func (s *Store) backupBeforeMigration(path string) error {
	var outdated bool
	err := s.db.QueryRow(`SELECT
		EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'members')
		AND (SELECT user_version FROM pragma_user_version) < ?`, schemaVersion).Scan(&outdated)
	if err != nil {
		return fmt.Errorf("examen de la base : %w", err)
	}
	if !outdated {
		return nil
	}
	target, err := s.copyTo(path + ".avant-go-" + time.Now().UTC().Format("20060102-150405") + "-*")
	if err != nil {
		return fmt.Errorf("sauvegarde avant migration, base laissée intacte : %w", err)
	}
	log.Printf("base à migrer, copie enregistrée dans %s", target)
	return nil
}

// copyTo écrit une copie cohérente (journal compris) dans un fichier réservé
// au compte du service : elle contient les empreintes des mots de passe.
func (s *Store) copyTo(pattern string) (string, error) {
	file, err := os.CreateTemp(filepath.Dir(pattern), filepath.Base(pattern))
	if err != nil {
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}
	// VACUUM INTO accepte un fichier existant vide.
	if _, err := s.db.Exec("VACUUM INTO ?", file.Name()); err != nil {
		if removeErr := os.Remove(file.Name()); removeErr != nil {
			log.Printf("copie incomplète à supprimer : %v", removeErr)
		}
		return "", err
	}
	return file.Name(), nil
}
