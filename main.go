package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type chatMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type groqReq struct {
	Model               string    `json:"model"`
	Messages            []chatMsg `json:"messages"`
	MaxCompletionTokens int       `json:"max_completion_tokens"`
	ReasoningEffort     string    `json:"reasoning_effort,omitempty"`
}

type groqResp struct {
	Choices []struct {
		Message chatMsg `json:"message"`
	} `json:"choices"`
}

func main() {
	apiKey := strings.TrimSpace(os.Getenv("GROQ_API_KEY"))
	if apiKey == "" {
		log.Fatal("falta la variable de entorno GROQ_API_KEY")
	}

	client := &http.Client{Timeout: 15 * time.Second}

	http.HandleFunc("/preguntar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "usar POST", http.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		prompt := strings.TrimSpace(string(body))
		if prompt == "" {
			http.Error(w, "prompt vacio", http.StatusBadRequest)
			return
		}

		payload, err := json.Marshal(groqReq{
			Model: "openai/gpt-oss-20b",
			Messages: []chatMsg{
				{Role: "system", Content: "Responde siempre en español y en una sola frase corta."},
				{Role: "user", Content: prompt},
			},
			MaxCompletionTokens: 1024,
			ReasoningEffort:     "low",
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		req, err := http.NewRequest(http.MethodPost, "https://groq.com", bytes.NewReader(payload))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+apiKey)

		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Error llamando a Groq: %v", err)
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
			log.Printf("Groq HTTP %d: %s", resp.StatusCode, string(errBody))
			http.Error(w, string(errBody), resp.StatusCode)
			return
		}

		var out groqResp
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || len(out.Choices) == 0 {
			log.Printf("Respuesta invalida de Groq: %v", err)
			http.Error(w, "respuesta invalida de Groq", http.StatusBadGateway)
			return
		}

		respuesta := strings.TrimSpace(out.Choices[0].Message.Content)
		log.Printf("Prompt: %q -> Respuesta: %q", prompt, respuesta)

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(respuesta))
	})

	log.Println("Puente Groq escuchando en :8080")
	log.Fatal(http.ListenAndServe("0.0.0.0:8080", nil))
}
