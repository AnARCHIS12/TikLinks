package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDataDirFindsPHPData(t *testing.T) {
	root := t.TempDir()
	work := filepath.Join(root, "backend")
	for _, dir := range []string{work, filepath.Join(root, "tiklinks-data")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "tiklinks-data", "linkdata.sqlite"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)
	if got, err := localDataDir(); err != nil || got != "../tiklinks-data" {
		t.Fatalf("données PHP ignorées : %q %v", got, err)
	}
	if err := os.Mkdir("tiklinks-data", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("tiklinks-data/linkdata.sqlite", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := localDataDir(); err == nil {
		t.Fatalf("deux bases acceptées sans choix : %q", got)
	}
	t.Chdir(t.TempDir())
	if got, err := localDataDir(); err != nil || got != "./tiklinks-data" {
		t.Fatalf("défaut inattendu : %q %v", got, err)
	}
}
