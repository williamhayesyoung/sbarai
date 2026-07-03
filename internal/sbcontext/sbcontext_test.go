package sbcontext

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractModule(t *testing.T) {
	reply := "Here's a battery widget.\n\n```lua\n-- name: Battery Widget\nlocal colors = require(\"colors\")\nprint(1)\n```\n"
	name, code := ExtractModule(reply)
	if name != "battery_widget" {
		t.Errorf("name = %q", name)
	}
	if !strings.HasPrefix(code, "-- name:") || !strings.Contains(code, "print(1)") || strings.Contains(code, "```") {
		t.Errorf("code = %q", code)
	}
}

func TestExtractModuleNoFenceNoName(t *testing.T) {
	name, code := ExtractModule("print(2)")
	if name != "sbarai_widget" {
		t.Errorf("name = %q", name)
	}
	if strings.TrimSpace(code) != "print(2)" {
		t.Errorf("code = %q", code)
	}
}

func TestBuildIncludesConfig(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "colors.lua"), []byte("return { red = 1 }"), 0o644)
	got := Build(dir)
	if !strings.Contains(got, "colors.lua") || !strings.Contains(got, "red = 1") {
		t.Errorf("context missing colors.lua content")
	}
}

func TestBuildEmptyDir(t *testing.T) {
	got := Build(t.TempDir())
	if !strings.Contains(got, "no existing config") {
		t.Errorf("expected fallback note")
	}
}
