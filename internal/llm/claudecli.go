package llm

import (
	"fmt"
	"os/exec"
	"strings"
)

type claudeCLI struct {
	path  string
	model string
}

func newClaudeCLI(model string) (Backend, error) {
	path, err := exec.LookPath("claude")
	if err != nil {
		return nil, fmt.Errorf("claude CLI not found in PATH")
	}
	return &claudeCLI{path: path, model: model}, nil
}

func (c *claudeCLI) Name() string { return "claude-cli" }

func (c *claudeCLI) Generate(system string, msgs []Message) (string, error) {
	// claude -p takes a single prompt; flatten the conversation into it.
	var b strings.Builder
	for _, m := range msgs {
		fmt.Fprintf(&b, "[%s]\n%s\n\n", m.Role, m.Content)
	}
	args := []string{"-p", "--output-format", "text", "--append-system-prompt", system}
	if c.model != "" {
		args = append(args, "--model", c.model)
	}
	cmd := exec.Command(c.path, args...)
	cmd.Stdin = strings.NewReader(b.String())
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("claude CLI: %w: %s", err, truncate(string(out), 300))
	}
	return string(out), nil
}
