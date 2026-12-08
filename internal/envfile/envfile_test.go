package envfile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFillsMissingKeysAndKeepsExistingOnes(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	body := []byte("# comment\n\nKEEP_SKILLPATH=from-file\nNEW_SKILLPATH=\"from-file\"\nBROKEN\n")
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KEEP_SKILLPATH", "from-env")
	t.Setenv("NEW_SKILLPATH", "")
	if err := Load(path); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("KEEP_SKILLPATH"); got != "from-env" {
		t.Fatalf("existing key = %q", got)
	}
	if got := os.Getenv("NEW_SKILLPATH"); got != "from-file" {
		t.Fatalf("new key = %q", got)
	}
}

func TestLoadIgnoresAMissingFile(t *testing.T) {
	if err := Load(filepath.Join(t.TempDir(), "missing.env")); err != nil {
		t.Fatal(err)
	}
}
