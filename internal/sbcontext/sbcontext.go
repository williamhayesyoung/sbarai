// Package sbcontext builds LLM prompt context from the user's sketchybar config
// so generated modules match their existing conventions.
package sbcontext

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DefaultDir returns ~/.config/sketchybar.
func DefaultDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "sketchybar")
}

const maxFileBytes = 4096

// contextFiles are included (if present) to teach the model the user's style.
var contextFiles = []string{
	"colors.lua",
	"icons.lua",
	"settings.lua",
	"items/init.lua",
	"items/front_app.lua",
}

// Build assembles the system-prompt context from configDir.
func Build(configDir string) string {
	var b strings.Builder
	b.WriteString(systemPrompt)
	b.WriteString("\n\n# User's existing sketchybar config\n")
	found := false
	for _, rel := range contextFiles {
		data, err := os.ReadFile(filepath.Join(configDir, rel))
		if err != nil {
			continue
		}
		found = true
		content := string(data)
		if len(content) > maxFileBytes {
			content = content[:maxFileBytes] + "\n-- [truncated]"
		}
		fmt.Fprintf(&b, "\n## %s\n```lua\n%s\n```\n", rel, content)
	}
	if !found {
		b.WriteString("\n(no existing config found; use sensible SbarLua defaults)\n")
	}
	return b.String()
}

const systemPrompt = `You are sbarai, a generator of sketchybar modules written in Lua for the SbarLua API (sbar = require("sketchybar")).

Rules:
- Output exactly ONE fenced lua code block and nothing else outside it except a one-line summary.
- The FIRST line inside the block must be a comment: -- name: <snake_case_slug>
- The module will be saved as items/<slug>.lua and loaded via require("items.<slug>"); write it as a standalone file in that style.
- Match the user's existing conventions: require("colors"), require("settings"), require("icons") where appropriate.
- Use sbar.add, item:subscribe, sbar.exec for shell data; prefer update_freq + routine events over busy loops.
- Never use os.execute for data fetching inside callbacks; use sbar.exec with its async callback.
- Keep it self-contained and syntactically valid Lua.`

// ExtractModule parses the model reply: returns the lua code (fences stripped)
// and the module name from the leading "-- name:" comment. Falls back to
// "sbarai_widget" when no name comment is present.
func ExtractModule(reply string) (name, code string) {
	code = reply
	if i := strings.Index(code, "```"); i >= 0 {
		code = code[i+3:]
		// drop language tag line
		if j := strings.Index(code, "\n"); j >= 0 {
			code = code[j+1:]
		}
		if k := strings.LastIndex(code, "```"); k >= 0 {
			code = code[:k]
		}
	}
	code = strings.TrimSpace(code) + "\n"
	name = "sbarai_widget"
	first, _, _ := strings.Cut(code, "\n")
	if rest, ok := strings.CutPrefix(strings.TrimSpace(first), "-- name:"); ok {
		if slug := sanitizeSlug(rest); slug != "" {
			name = slug
		}
	}
	return name, code
}

func sanitizeSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		case r == '-' || r == ' ':
			b.WriteRune('_')
		}
	}
	return strings.Trim(b.String(), "_")
}
