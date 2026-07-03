package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type openRouter struct {
	apiKey string
	model  string
	client *http.Client
}

func newOpenRouter(model string) (Backend, error) {
	key := os.Getenv("OPENROUTER_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("OPENROUTER_API_KEY not set")
	}
	if model == "" {
		model = defaultOpenRouterModel
	}
	return &openRouter{apiKey: key, model: model, client: &http.Client{Timeout: 120 * time.Second}}, nil
}

func (o *openRouter) Name() string { return "openrouter/" + o.model }

type orMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (o *openRouter) Generate(system string, msgs []Message) (string, error) {
	payload := []orMessage{{Role: "system", Content: system}}
	for _, m := range msgs {
		payload = append(payload, orMessage{Role: m.Role, Content: m.Content})
	}
	body, _ := json.Marshal(map[string]any{
		"model":    o.model,
		"messages": payload,
	})
	req, err := http.NewRequest("POST", "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+o.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := o.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("openrouter: %s: %s", resp.Status, truncate(string(data), 300))
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("openrouter: bad response: %w", err)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("openrouter: empty response")
	}
	return out.Choices[0].Message.Content, nil
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}
