// Hello Agent — a starter Vlinder agent in Go.
//
// Greets users, remembers names across sessions via KV storage,
// and fetches fun facts via LLM inference.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	kvBaseURL    = "http://sqlite-kv.vlinder.local:3544"
	inferBaseURL = "http://ollama.vlinder.local:3544"
	inferModel   = "phi3"
	namePath     = "/user/name"
)

// ---------------------------------------------------------------------------
// Platform service clients
// ---------------------------------------------------------------------------

func kvGet(path string) (string, error) {
	body, _ := json.Marshal(map[string]string{"path": path})
	resp, err := http.Post(kvBaseURL+"/get", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	return string(out), err
}

func kvPut(path, content string) error {
	body, _ := json.Marshal(map[string]string{"path": path, "content": content})
	resp, err := http.Post(kvBaseURL+"/put", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func infer(prompt string, maxTokens int) (string, error) {
	payload := map[string]any{
		"model": inferModel,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"max_tokens": maxTokens,
	}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(inferBaseURL+"/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return "", err
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}
	return result.Choices[0].Message.Content, nil
}

// ---------------------------------------------------------------------------
// Agent logic
// ---------------------------------------------------------------------------

func invoke(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	text := strings.TrimSpace(string(body))
	lower := strings.ToLower(text)

	var response string

	switch {
	case text == "":
		response = "Hello! Tell me your name with: my name is <name>"

	case strings.HasPrefix(lower, "my name is "):
		name := strings.TrimSpace(text[len("my name is "):])
		if err := kvPut(namePath, name); err != nil {
			response = fmt.Sprintf("Error saving name: %v", err)
		} else {
			response = fmt.Sprintf("Nice to meet you, %s! I'll remember that.", name)
		}

	case lower == "who am i" || lower == "who am i?" || lower == "what is my name" || lower == "what is my name?":
		name, err := kvGet(namePath)
		if err != nil || strings.TrimSpace(name) == "" {
			response = "I don't know your name yet. Tell me with: my name is <name>"
		} else {
			response = fmt.Sprintf("You're %s!", strings.Trim(name, "\""))
		}

	case lower == "surprise me" || lower == "surprise me!" || lower == "fun fact":
		fact, err := infer("Tell me a short, surprising fun fact in one sentence.", 256)
		if err != nil {
			response = fmt.Sprintf("I tried to think of something fun but hit an error: %v", err)
		} else {
			response = fact
		}

	default:
		name, err := kvGet(namePath)
		if err != nil || strings.TrimSpace(name) == "" {
			response = "Hello! Tell me your name with: my name is <name>"
		} else {
			response = fmt.Sprintf("Hello, %s! Say 'surprise me' for a fun fact, or tell me something.", strings.Trim(name, "\""))
		}
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(response))
}

func main() {
	http.HandleFunc("/invoke", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "expected POST", http.StatusMethodNotAllowed)
			return
		}
		invoke(w, r)
	})
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	fmt.Println("Hello Agent listening on :8080")
	http.ListenAndServe(":8080", nil)
}
