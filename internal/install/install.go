// Package install writes generated modules into the sketchybar config,
// always backing up the config directory first.
package install

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Backup copies configDir into configDir/.sbarai-backups/<timestamp>/ and
// returns the backup path.
func Backup(configDir string) (string, error) {
	dst := filepath.Join(configDir, ".sbarai-backups", time.Now().Format("2006-01-02_150405"))
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return "", err
	}
	err := filepath.Walk(configDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(configDir, path)
		if rel == "." || strings.HasPrefix(rel, ".sbarai-backups") || strings.HasPrefix(rel, ".git") {
			if info.IsDir() && rel != "." {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
	if err != nil {
		return "", fmt.Errorf("backup: %w", err)
	}
	return dst, nil
}

// SyntaxCheck runs luac -p on the code; nil error if luac is missing.
func SyntaxCheck(code string) error {
	luac, err := exec.LookPath("luac")
	if err != nil {
		return nil
	}
	tmp, err := os.CreateTemp("", "sbarai-*.lua")
	if err != nil {
		return nil
	}
	defer os.Remove(tmp.Name())
	tmp.WriteString(code)
	tmp.Close()
	out, err := exec.Command(luac, "-p", tmp.Name()).CombinedOutput()
	if err != nil {
		return fmt.Errorf("lua syntax error:\n%s", strings.ReplaceAll(string(out), tmp.Name(), "module"))
	}
	return nil
}

// Install writes items/<name>.lua and wires require("items.<name>") into
// items/init.lua (created if absent). Caller must Backup first.
func Install(configDir, name, code string) error {
	itemsDir := filepath.Join(configDir, "items")
	if err := os.MkdirAll(itemsDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(itemsDir, name+".lua"), []byte(code), 0o644); err != nil {
		return err
	}
	initPath := filepath.Join(itemsDir, "init.lua")
	reqLine := fmt.Sprintf("require(\"items.%s\")", name)
	data, err := os.ReadFile(initPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if strings.Contains(string(data), reqLine) {
		return nil
	}
	content := string(data)
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	content += reqLine + "\n"
	return os.WriteFile(initPath, []byte(content), 0o644)
}

// Reload asks sketchybar to reload its config.
func Reload() error {
	out, err := exec.Command("sketchybar", "--reload").CombinedOutput()
	if err != nil {
		return fmt.Errorf("sketchybar --reload: %w: %s", err, string(out))
	}
	return nil
}

// Restore copies a backup made by Backup back over configDir.
func Restore(configDir, backupDir string) error {
	return filepath.Walk(backupDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(backupDir, path)
		if rel == "." {
			return nil
		}
		target := filepath.Join(configDir, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
}
