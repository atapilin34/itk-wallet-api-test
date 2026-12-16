package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadEnvFile_SetsValues(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.env")
	content := "# comment\nDB_HOST=localhost\nDB_PORT=5432\nAPP_PORT=8080\n"
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("DB_HOST", "")
	// Ensure var is unset for the test
	if err := os.Unsetenv("DB_HOST"); err != nil {
		t.Fatal(err)
	}
	if err := os.Unsetenv("DB_PORT"); err != nil {
		t.Fatal(err)
	}
	if err := os.Unsetenv("APP_PORT"); err != nil {
		t.Fatal(err)
	}

	if err := LoadEnvFile(p); err != nil {
		t.Fatalf("LoadEnvFile error: %v", err)
	}

	if got := os.Getenv("DB_HOST"); got != "localhost" {
		t.Fatalf("DB_HOST=%q", got)
	}
	if got := os.Getenv("DB_PORT"); got != "5432" {
		t.Fatalf("DB_PORT=%q", got)
	}
	if got := os.Getenv("APP_PORT"); got != "8080" {
		t.Fatalf("APP_PORT=%q", got)
	}
}

func TestLoadEnvFile_DoesNotOverwriteExisting(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "config.env")
	if err := os.WriteFile(p, []byte("DB_HOST=fromfile\n"), 0644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("DB_HOST", "fromenv")
	if err := LoadEnvFile(p); err != nil {
		t.Fatalf("LoadEnvFile error: %v", err)
	}
	if got := os.Getenv("DB_HOST"); got != "fromenv" {
		t.Fatalf("expected existing env to win, got %q", got)
	}
}

func TestLoadEnvFile_MissingFile(t *testing.T) {
	err := LoadEnvFile("no-such-file.env")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}
