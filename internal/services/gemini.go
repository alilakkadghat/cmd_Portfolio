package services

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type ChatMessage struct {
	Role string // "user" or "model"
	Text string
}

type StreamChunk struct {
	Text string
	Done bool
	Err  error
}

type GeminiService struct {
	apiKey string
	model  string
	client *http.Client
}

func NewGeminiService(apiKey, model string) *GeminiService {
	if model == "" {
		model = "gemini-2.5-flash-lite"
	}
	return &GeminiService{
		apiKey: strings.TrimSpace(apiKey),
		model:  model,
		client: &http.Client{Timeout: 60 * time.Second},
	}
}

func (g *GeminiService) IsConfigured() bool {
	return g.apiKey != ""
}

type geminiRequest struct {
	SystemInstruction *geminiContent  `json:"system_instruction,omitempty"`
	Contents          []geminiContent `json:"contents"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiStreamResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (g *GeminiService) StreamChat(ctx context.Context, systemPrompt string, history []ChatMessage) <-chan StreamChunk {
	out := make(chan StreamChunk, 32)

	go func() {
		defer close(out)

		if !g.IsConfigured() {
			out <- StreamChunk{
				Text: "AI Assistant is running in offline preview mode (GEMINI_API_KEY not set on server). Ask Aliasgar directly via the [Hire Me] tab or at mail@imalibtw.in!",
				Done: true,
			}
			return
		}

		contents := make([]geminiContent, 0, len(history))
		for _, m := range history {
			role := m.Role
			if role != "user" && role != "model" {
				role = "user"
			}
			contents = append(contents, geminiContent{
				Role:  role,
				Parts: []geminiPart{{Text: m.Text}},
			})
		}

		payload := geminiRequest{
			SystemInstruction: &geminiContent{
				Parts: []geminiPart{{Text: systemPrompt}},
			},
			Contents: contents,
		}

		bodyBytes, err := json.Marshal(payload)
		if err != nil {
			out <- StreamChunk{Err: err, Done: true}
			return
		}

		url := fmt.Sprintf(
			"https://generativelanguage.googleapis.com/v1beta/models/%s:streamGenerateContent?alt=sse&key=%s",
			g.model, g.apiKey,
		)

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
		if err != nil {
			out <- StreamChunk{Err: err, Done: true}
			return
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := g.client.Do(req)
		if err != nil {
			out <- StreamChunk{Err: fmt.Errorf("request failed: %w", err), Done: true}
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
			out <- StreamChunk{
				Err:  fmt.Errorf("gemini API error (%d): %s", resp.StatusCode, strings.TrimSpace(string(errBody))),
				Done: true,
			}
			return
		}

		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			dataStr := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if dataStr == "" || dataStr == "[DONE]" {
				continue
			}

			var parsed geminiStreamResponse
			if err := json.Unmarshal([]byte(dataStr), &parsed); err != nil {
				continue
			}
			if parsed.Error != nil {
				out <- StreamChunk{Err: fmt.Errorf(parsed.Error.Message), Done: true}
				return
			}
			for _, cand := range parsed.Candidates {
				for _, part := range cand.Content.Parts {
					if part.Text != "" {
						out <- StreamChunk{Text: part.Text}
					}
				}
			}
		}

		if err := scanner.Err(); err != nil && ctx.Err() == nil {
			out <- StreamChunk{Err: err, Done: true}
			return
		}
		out <- StreamChunk{Done: true}
	}()

	return out
}
