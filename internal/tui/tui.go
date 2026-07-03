// Package tui implements the sbarai Bubble Tea application.
package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/williamhayesyoung/sbarai/internal/install"
	"github.com/williamhayesyoung/sbarai/internal/llm"
	"github.com/williamhayesyoung/sbarai/internal/sbcontext"
)

type state int

const (
	statePrompt state = iota
	stateGenerating
	statePreview
	stateRefine
	stateInstalling
	stateDone
	stateError
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	okStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("114"))
	borderStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240")).Padding(0, 1)
	chipStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Background(lipgloss.Color("236")).Padding(0, 1)
	selChipStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("232")).Background(lipgloss.Color("212")).Padding(0, 1)
)

// Model is the top-level Bubble Tea model.
type Model struct {
	state     state
	backend   llm.Backend
	configDir string
	system    string

	input    textinput.Model
	spin     spinner.Model
	view     viewport.Model
	width    int
	height   int

	msgs      []llm.Message
	modName   string
	modCode   string
	summary   string
	backupDir     string
	installedName string
	errMsg        string
	doneMsg   string

	modules  []string // existing items/*.lua module names
	selected int      // index into modules; -1 = none (text input active)
}

// New builds the initial model.
func New(backend llm.Backend, configDir string) Model {
	ti := textinput.New()
	ti.Placeholder = "describe your widget (e.g. battery percentage with icon, updates every 60s)"
	ti.Focus()
	ti.CharLimit = 500
	sp := spinner.New(spinner.WithSpinner(spinner.Dot))
	return Model{
		state:     statePrompt,
		backend:   backend,
		configDir: configDir,
		system:    sbcontext.Build(configDir),
		input:     ti,
		spin:      sp,
		view:      viewport.New(80, 20),
		modules:   listModules(configDir),
		selected:  -1,
	}
}

// listModules returns module names from items/*.lua, excluding init.
func listModules(configDir string) []string {
	entries, err := os.ReadDir(filepath.Join(configDir, "items"))
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".lua") || e.Name() == "init.lua" {
			continue
		}
		names = append(names, strings.TrimSuffix(e.Name(), ".lua"))
	}
	sort.Strings(names)
	return names
}

func (m Model) Init() tea.Cmd { return textinput.Blink }

type genResultMsg struct {
	reply string
	err   error
}

type installResultMsg struct {
	backupDir string
	err       error
}

type editorDoneMsg struct {
	code string
	err  error
}

func (m Model) generateCmd() tea.Cmd {
	msgs := append([]llm.Message(nil), m.msgs...)
	sys, backend := m.system, m.backend
	return func() tea.Msg {
		reply, err := backend.Generate(sys, msgs)
		return genResultMsg{reply: reply, err: err}
	}
}

func (m Model) installCmd() tea.Cmd {
	dir, name, code := m.configDir, m.modName, m.modCode
	return func() tea.Msg {
		if err := install.SyntaxCheck(code); err != nil {
			return installResultMsg{err: err}
		}
		backup, err := install.Backup(dir)
		if err != nil {
			return installResultMsg{err: err}
		}
		if err := install.Install(dir, name, code); err != nil {
			return installResultMsg{backupDir: backup, err: err}
		}
		if err := install.Reload(); err != nil {
			return installResultMsg{backupDir: backup, err: fmt.Errorf("installed, but reload failed: %w", err)}
		}
		return installResultMsg{backupDir: backup}
	}
}

func editorCmd(code string) tea.Cmd {
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "vi"
	}
	tmp, err := os.CreateTemp("", "sbarai-edit-*.lua")
	if err != nil {
		return func() tea.Msg { return editorDoneMsg{err: err} }
	}
	tmp.WriteString(code)
	tmp.Close()
	c := exec.Command(editor, tmp.Name())
	return tea.ExecProcess(c, func(err error) tea.Msg {
		defer os.Remove(tmp.Name())
		if err != nil {
			return editorDoneMsg{err: err}
		}
		data, rerr := os.ReadFile(tmp.Name())
		return editorDoneMsg{code: string(data), err: rerr}
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.view.Width = msg.Width - 4
		m.view.Height = msg.Height - 8
		m.input.Width = msg.Width - 6
		return m, nil

	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		return m.handleKey(msg)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd

	case genResultMsg:
		if msg.err != nil {
			m.state = stateError
			m.errMsg = msg.err.Error()
			return m, nil
		}
		m.msgs = append(m.msgs, llm.Message{Role: "assistant", Content: msg.reply})
		m.modName, m.modCode = sbcontext.ExtractModule(msg.reply)
		if m.installedName != "" {
			// Refining an installed module: keep writing to the same file.
			m.modName = m.installedName
		}
		if i := strings.Index(msg.reply, "```"); i > 0 {
			m.summary = strings.TrimSpace(msg.reply[:i])
		}
		m.state = statePreview
		m.view.SetContent(m.modCode)
		m.view.GotoTop()
		return m, nil

	case installResultMsg:
		m.backupDir = msg.backupDir
		if msg.err != nil {
			m.state = stateError
			m.errMsg = msg.err.Error()
			if msg.backupDir != "" {
				m.errMsg += "\n\nBackup: " + msg.backupDir + "  (press R to restore it)"
			}
			return m, nil
		}
		m.state = stateDone
		m.installedName = m.modName
		m.doneMsg = fmt.Sprintf("Installed items/%s.lua and reloaded sketchybar.\nBackup: %s", m.modName, msg.backupDir)
		return m, nil

	case editorDoneMsg:
		if msg.err == nil && strings.TrimSpace(msg.code) != "" {
			m.modCode = msg.code
			m.view.SetContent(m.modCode)
		}
		m.state = statePreview
		return m, nil
	}
	return m, nil
}

// loadModule opens an existing installed module for preview/refine.
func (m Model) loadModule(name string) (tea.Model, tea.Cmd) {
	data, err := os.ReadFile(filepath.Join(m.configDir, "items", name+".lua"))
	if err != nil {
		m.state = stateError
		m.errMsg = err.Error()
		return m, nil
	}
	m.modName = name
	m.installedName = name
	m.modCode = string(data)
	m.summary = "existing module loaded from your config"
	// Seed the conversation so refinements have the current code as context.
	m.msgs = []llm.Message{
		{Role: "user", Content: fmt.Sprintf("Here is my existing module items/%s.lua. I will ask for revisions.", name)},
		{Role: "assistant", Content: fmt.Sprintf("```lua\n%s```", m.modCode)},
	}
	m.state = statePreview
	m.view.SetContent(m.modCode)
	m.view.GotoTop()
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.state {
	case statePrompt, stateRefine:
		// Module selector: left/right browse existing modules when the
		// text input is empty (arrows otherwise move the input cursor).
		if m.state == statePrompt && len(m.modules) > 0 && m.input.Value() == "" {
			switch msg.Type {
			case tea.KeyLeft, tea.KeyRight:
				if m.selected == -1 {
					m.selected = 0
				} else if msg.Type == tea.KeyRight && m.selected < len(m.modules)-1 {
					m.selected++
				} else if msg.Type == tea.KeyLeft && m.selected > 0 {
					m.selected--
				}
				return m, nil
			case tea.KeyEnter:
				if m.selected >= 0 {
					return m.loadModule(m.modules[m.selected])
				}
			case tea.KeyEsc:
				if m.selected >= 0 {
					m.selected = -1
					return m, nil
				}
			}
		}
		switch msg.Type {
		case tea.KeyEnter:
			text := strings.TrimSpace(m.input.Value())
			if text == "" {
				return m, nil
			}
			if m.state == stateRefine {
				text = "Revise the module: " + text
			}
			m.msgs = append(m.msgs, llm.Message{Role: "user", Content: text})
			m.input.Reset()
			m.state = stateGenerating
			return m, tea.Batch(m.spin.Tick, m.generateCmd())
		case tea.KeyEsc:
			if m.state == stateRefine {
				m.state = statePreview
				return m, nil
			}
			return m, tea.Quit
		}
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd

	case statePreview:
		switch msg.String() {
		case "s":
			m.state = stateInstalling
			return m, tea.Batch(m.spin.Tick, m.installCmd())
		case "r":
			m.state = stateRefine
			m.input.Placeholder = "what should change?"
			m.input.Focus()
			return m, textinput.Blink
		case "e":
			return m, editorCmd(m.modCode)
		case "q", "esc":
			return m, tea.Quit
		}
		var cmd tea.Cmd
		m.view, cmd = m.view.Update(msg)
		return m, cmd

	case stateError:
		switch msg.String() {
		case "R":
			if m.backupDir != "" {
				if err := install.Restore(m.configDir, m.backupDir); err != nil {
					m.errMsg = "restore failed: " + err.Error()
					return m, nil
				}
				install.Reload()
				m.state = stateDone
				m.doneMsg = "Restored config from backup and reloaded."
			}
			return m, nil
		case "r":
			m.state = stateRefine
			m.input.Placeholder = "what should change?"
			m.input.Focus()
			return m, textinput.Blink
		case "q", "esc":
			return m, tea.Quit
		}
		if len(m.msgs) == 0 {
			m.state = statePrompt
		}
		return m, nil

	case stateDone:
		if msg.Type == tea.KeyUp {
			m.state = stateRefine
			m.input.Placeholder = "what should change?"
			m.input.Focus()
			return m, textinput.Blink
		}
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) View() string {
	header := titleStyle.Render("sbarai") + dimStyle.Render("  prompt → sketchybar module  ·  backend: "+m.backend.Name())
	var body string
	switch m.state {
	case statePrompt:
		body = "\nDescribe the widget you want:\n\n" + m.input.View() + "\n"
		if len(m.modules) > 0 {
			var chips []string
			for i, name := range m.modules {
				if i == m.selected {
					chips = append(chips, selChipStyle.Render(name))
				} else {
					chips = append(chips, chipStyle.Render(name))
				}
			}
			body += "\nInstalled modules:\n" + strings.Join(chips, " ") + "\n"
		}
		hint := "enter: generate · esc: quit"
		if m.selected >= 0 {
			hint = "enter: edit " + m.modules[m.selected] + " · esc: deselect"
		} else if len(m.modules) > 0 {
			hint += " · ←/→: select module to edit"
		}
		body += "\n" + dimStyle.Render(hint)
	case stateRefine:
		body = "\nRefine " + titleStyle.Render(m.modName) + ":\n\n" + m.input.View() + "\n\n" + dimStyle.Render("enter: regenerate · esc: back to preview")
	case stateGenerating:
		body = "\n" + m.spin.View() + " generating…"
	case stateInstalling:
		body = "\n" + m.spin.View() + " backing up config, installing, reloading…"
	case statePreview:
		info := titleStyle.Render("items/"+m.modName+".lua")
		if m.summary != "" {
			info += "\n" + dimStyle.Render(m.summary)
		}
		body = "\n" + info + "\n" + borderStyle.Render(m.view.View()) + "\n" +
			dimStyle.Render("s: install · r: refine · e: edit in $EDITOR · ↑/↓ scroll · q: quit")
	case stateDone:
		body = "\n" + okStyle.Render("✓ "+m.doneMsg) + "\n\n" + dimStyle.Render("↑: refine installed module · any other key: quit")
	case stateError:
		body = "\n" + errStyle.Render("✗ "+m.errMsg) + "\n\n" + dimStyle.Render("r: refine · q: quit")
	}
	return header + "\n" + body + "\n"
}
