// Hello Agent — a starter Vlinder agent in Go.
//
// Demonstrates all bridge helper functions. The main logic uses KV storage
// (to remember the user's name) and inference (for fun facts). The remaining
// helpers are defined so you can see how to call every service.
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

var bridgeURL = getenv("VLINDER_BRIDGE_URL", "http://host.containers.internal:9000")

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// ---------------------------------------------------------------------------
// Bridge helpers — one function per SDK operation
// ---------------------------------------------------------------------------

func bridgeCall(path string, body any) (string, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	resp, err := http.Post(bridgeURL+path, "application/json", bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	return string(out), err
}

func infer(prompt string, maxTokens int) (string, error) {
	return bridgeCall("/infer", map[string]any{"model": "phi3", "prompt": prompt, "max_tokens": maxTokens})
}

func embed(text string) (string, error) {
	return bridgeCall("/embed", map[string]any{"model": "phi3", "text": text})
}

func kvGet(path string) (string, error) {
	return bridgeCall("/kv/get", map[string]any{"path": path})
}

func kvPut(path, content string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(content))
	return bridgeCall("/kv/put", map[string]any{"path": path, "content": encoded})
}

func kvList(prefix string) (string, error) {
	return bridgeCall("/kv/list", map[string]any{"path": prefix})
}

func kvDelete(path string) (string, error) {
	return bridgeCall("/kv/delete", map[string]any{"path": path})
}

func vectorStore(key string, vector []float64, metadata string) (string, error) {
	return bridgeCall("/vector/store", map[string]any{"key": key, "vector": vector, "metadata": metadata})
}

func vectorSearch(vector []float64, limit int) (string, error) {
	return bridgeCall("/vector/search", map[string]any{"vector": vector, "limit": limit})
}

func vectorDelete(key string) (string, error) {
	return bridgeCall("/vector/delete", map[string]any{"key": key})
}

func delegate(agent, input string) (string, error) {
	return bridgeCall("/delegate", map[string]any{"agent": agent, "input": input})
}

func wait(handle string) (string, error) {
	return bridgeCall("/wait", map[string]any{"handle": handle})
}

// ---------------------------------------------------------------------------
// Agent logic
// ---------------------------------------------------------------------------

func handleMessage(userInput string) string {
	text := strings.TrimSpace(strings.ToLower(userInput))

	if strings.HasPrefix(text, "my name is ") {
		name := strings.TrimSpace(userInput)[len("my name is "):]
		if _, err := kvPut("/user/name", name); err != nil {
			return fmt.Sprintf("Error saving name: %v", err)
		}
		return fmt.Sprintf("Nice to meet you, %s! I'll remember that.", name)
	}

	if text == "who am i" || text == "who am i?" || text == "what is my name" || text == "what is my name?" {
		name, err := kvGet("/user/name")
		if err != nil {
			return "I don't know your name yet. Tell me with: my name is <name>"
		}
		return fmt.Sprintf("You're %s!", name)
	}

	if text == "surprise me" || text == "surprise me!" {
		fact, err := infer("Tell me a short, surprising fun fact in one sentence.", 256)
		if err != nil {
			return fmt.Sprintf("I tried to think of something fun but hit an error: %v", err)
		}
		return fact
	}

	name, err := kvGet("/user/name")
	if err != nil {
		return "Hello! Tell me your name with: my name is <name>"
	}
	return fmt.Sprintf("Hello, %s! Say 'surprise me' for a fun fact, or tell me something.", name)
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/health" {
			w.Write([]byte("ok"))
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "expected POST", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		response := handleMessage(string(body))
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte(response))
	})

	fmt.Println("Hello Agent listening on :8080")
	http.ListenAndServe(":8080", nil)
}
