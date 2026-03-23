// Package claude drafts Reddit comments using the Groq API (OpenAI-compatible).
package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/krisalay/reddit-karma-bot/internal/reddit"
)

// ModelBest is used for manual /scan and daily briefing — best quality.
const ModelBest = "llama-3.3-70b-versatile"

// ModelFast is used for background hourly scans — faster, 14.4K RPD limit.
const ModelFast = "llama-3.1-8b-instant"

const groqEndpoint = "https://api.groq.com/openai/v1/chat/completions"

// CommentDraft holds a single drafted comment with its tone.
type CommentDraft struct {
	Tone string `json:"tone"`
	Text string `json:"text"`
}

// DraftResult contains the AI-generated drafts for a post.
type DraftResult struct {
	KarmaPotential int            `json:"karma_potential"`
	Strategy       string         `json:"strategy"`
	Comments       []CommentDraft `json:"comments"`
}

type groqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type groqRequest struct {
	Model          string        `json:"model"`
	Messages       []groqMessage `json:"messages"`
	ResponseFormat struct {
		Type string `json:"type"`
	} `json:"response_format"`
	MaxTokens int `json:"max_tokens"`
}

type groqResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

var httpClient = &http.Client{Timeout: 30 * time.Second}

// DraftComments calls Groq to draft comment options for a Reddit post.
// Pass model as "" to use ModelBest. Use ModelFast for background scans.
func DraftComments(post reddit.Post, apiKey string, model string) (DraftResult, error) {
	if model == "" {
		model = ModelBest
	}

	systemPrompt := "You are a Reddit comment strategist helping a software developer grow karma organically. " +
		"Draft comments that sound human, add real value, are 2-5 sentences each, never use bullet points, " +
		"and match the culture of the subreddit."

	userPrompt := fmt.Sprintf(
		"Subreddit: r/%s\nTitle: %s\nBody: %s\nScore: %d\nComments: %d\n\n"+
			"Respond in JSON only with this shape:\n"+
			`{"karma_potential":7,"strategy":"one sentence","comments":[{"tone":"helpful","text":"..."},{"tone":"technical","text":"..."},{"tone":"conversational","text":"..."}]}`,
		post.Subreddit, post.Title, post.SelfText, post.Score, post.NumComments,
	)

	payload := groqRequest{
		Model:     model,
		MaxTokens: 1024,
		Messages: []groqMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
	}
	payload.ResponseFormat.Type = "json_object"

	body, err := json.Marshal(payload)
	if err != nil {
		return DraftResult{}, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, groqEndpoint, bytes.NewReader(body))
	if err != nil {
		return DraftResult{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return DraftResult{}, fmt.Errorf("groq request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return DraftResult{}, fmt.Errorf("groq HTTP %d: %s", resp.StatusCode, b)
	}

	var groqResp groqResponse
	if err := json.NewDecoder(resp.Body).Decode(&groqResp); err != nil {
		return DraftResult{}, fmt.Errorf("decode groq response: %w", err)
	}
	if len(groqResp.Choices) == 0 {
		return DraftResult{}, fmt.Errorf("empty choices from Groq")
	}

	raw := strings.TrimSpace(groqResp.Choices[0].Message.Content)
	if strings.HasPrefix(raw, "```") {
		lines := strings.Split(raw, "\n")
		if len(lines) > 2 {
			raw = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}

	var result DraftResult
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return DraftResult{}, fmt.Errorf("parse JSON: %w (raw: %s)", err, raw)
	}
	return result, nil
}
