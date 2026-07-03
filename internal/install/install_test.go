package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallWiresRequire(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "items"), 0o755)
	os.WriteFile(filepath.Join(dir, "items", "init.lua"), []byte("require(\"items.apple\")\n"), 0o644)

	if err := Install(dir, "battery", "print(1)\n"); err != nil {
		t.Fatal(err)
	}
	code, _ := os.ReadFile(filepath.Join(dir, "items", "battery.lua"))
	if string(code) != "print(1)\n" {
		t.Errorf("module = %q", code)
	}
	init1, _ := os.ReadFile(filepath.Join(dir, "items", "init.lua"))
	if !strings.Contains(string(init1), "require(\"items.battery\")") {
		t.Errorf("init.lua not wired: %q", init1)
	}

	// idempotent
	Install(dir, "battery", "print(1)\n")
	init2, _ := os.ReadFile(filepath.Join(dir, "items", "init.lua"))
	if strings.Count(string(init2), "items.battery") != 1 {
		t.Errorf("duplicate require: %q", init2)
	}
}

func TestBackupAndRestore(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "items"), 0o755)
	os.WriteFile(filepath.Join(dir, "items", "a.lua"), []byte("orig"), 0o644)

	backup, err := Backup(dir)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(backup, "items", "a.lua")); string(b) != "orig" {
		t.Fatalf("backup content = %q", b)
	}

	os.WriteFile(filepath.Join(dir, "items", "a.lua"), []byte("broken"), 0o644)
	if err := Restore(dir, backup); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "items", "a.lua")); string(b) != "orig" {
		t.Errorf("restored = %q", b)
	}
}

func TestBackupSkipsPreviousBackups(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "x.lua"), []byte("x"), 0o644)
	first, _ := Backup(dir)
	second, _ := Backup(dir)
	if _, err := os.Stat(filepath.Join(second, ".sbarai-backups")); !os.IsNotExist(err) {
		t.Errorf("second backup contains nested backups")
	}
	_ = first
}

func TestSyntaxCheck(t *testing.T) {
	if err := SyntaxCheck("print(1)\n"); err != nil {
		t.Errorf("valid lua rejected: %v", err)
	}
	if err := SyntaxCheck("local = = bad\n"); err == nil {
		if _, lookErr := exec.LookPath("luac"); lookErr == nil {
			t.Error("invalid lua accepted")
		}
	}
}
