// sbarai turns plain-language prompts into ready-to-use sketchybar Lua modules.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/williamhayesyoung/sbarai/internal/llm"
	"github.com/williamhayesyoung/sbarai/internal/sbcontext"
	"github.com/williamhayesyoung/sbarai/internal/tui"
)

func main() {
	configDir := flag.String("config", sbcontext.DefaultDir(), "sketchybar config directory")
	flag.Parse()

	backend, err := llm.Select(llm.LoadConfig())
	if err != nil {
		fmt.Fprintln(os.Stderr, "sbarai:", err)
		os.Exit(1)
	}

	p := tea.NewProgram(tui.New(backend, *configDir), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "sbarai:", err)
		os.Exit(1)
	}
}
