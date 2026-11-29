package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type GeminiProvider struct {
	Client *http.Client
}

func (g *GeminiProvider) Name() string { return "gemini" }

var geminiModels = []string{"gemini-2.5-flash", "gemini-2.0-flash"}

func (g *GeminiProvider) GenerateJSON(ctx context.Context, apiKey, systemPrompt, userPrompt string, image *ImageData) (string, error) {
	client := g.Client
	if client == nil {
		client = &http.Client{Timeout: DefaultTimeout}
	}

	userParts := []map[string]any{{"text": userPrompt}}
	if image != nil && image.Base64Data != "" && image.MimeType != "" {
		userParts = append(userParts, map[string]any{
			"inline_data": map[string]any{
				"mime_type": image.MimeType,
				"data":      image.Base64Data,
			},
		})
	}

	payload := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []map[string]any{{"text": systemPrompt}},
		},
		"contents": []map[string]any{
			{"role": "user", "parts": userParts},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"temperature":      0.7,
		},
	}
	bodyBytes, _ := json.Marshal(payload)

	var lastErr error
	for _, model := range geminiModels {
		endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, url.QueryEscape(apiKey))
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("gemini HTTP %d", resp.StatusCode)
			continue
		}
		var parsed struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil {
			lastErr = err
			continue
		}
		if len(parsed.Candidates) > 0 && len(parsed.Candidates[0].Content.Parts) > 0 {
			text := parsed.Candidates[0].Content.Parts[0].Text
			if text != "" {
				return text, nil
			}
		}
		lastErr = fmt.Errorf("empty gemini response")
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("gemini unavailable")
	}
	return "", lastErr
}
