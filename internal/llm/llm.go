// Package llm provides pluggable text-generation backends for sbarai.
package llm

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Message is one turn of the generation conversation.
type Message struct {
	Role    string // "user" or "assistant"
	Content string
}

// Backend generates a completion for a system prompt plus conversation.
type Backend interface {
	Name() string
	Generate(system string, msgs []Message) (string, error)
}

// Config is loaded from ~/.config/sbarai/config.toml.
type Config struct {
	Backend string `toml:"backend"` // "openrouter" | "claude-cli"
	Model   string `toml:"model"`
}

const defaultOpenRouterModel = "anthropic/claude-sonnet-4.5"

// LoadConfig reads the config file; missing file yields zero Config.
func LoadConfig() Config {
	var cfg Config
	home, err := os.UserHomeDir()
	if err != nil {
		return cfg
	}
	toml.DecodeFile(filepath.Join(home, ".config", "sbarai", "config.toml"), &cfg)
	return cfg
}

// Select picks a backend: explicit config wins, then OPENROUTER_API_KEY,
// then the claude CLI if installed.
func Select(cfg Config) (Backend, error) {
	switch cfg.Backend {
	case "openrouter":
		return newOpenRouter(cfg.Model)
	case "claude-cli":
		return newClaudeCLI(cfg.Model)
	case "":
		if os.Getenv("OPENROUTER_API_KEY") != "" {
			return newOpenRouter(cfg.Model)
		}
		if b, err := newClaudeCLI(cfg.Model); err == nil {
			return b, nil
		}
		return nil, fmt.Errorf("no backend available: set OPENROUTER_API_KEY, install the claude CLI, or configure ~/.config/sbarai/config.toml")
	default:
		return nil, fmt.Errorf("unknown backend %q (want openrouter or claude-cli)", cfg.Backend)
	}
}
