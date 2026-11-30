package llm

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

const DefaultTimeout = 35 * time.Second

var ErrNoCredentials = errors.New("chưa cấu hình API key LLM")

type ImageData struct {
	MimeType   string `json:"mimeType"`
	Base64Data string `json:"base64Data"`
}

type Request struct {
	SystemPrompt string
	UserPrompt   string
	Image        *ImageData
	Provider     string // "auto" | "gemini" | "openai" | "mock"
	UserAPIKey   string
}

type Result struct {
	RawJSON      string
	ProviderUsed string
}

type Provider interface {
	Name() string
	GenerateJSON(ctx context.Context, apiKey, systemPrompt, userPrompt string, image *ImageData) (string, error)
}

func GenerateJSON(ctx context.Context, req Request) (Result, error) {
	prov := strings.ToLower(strings.TrimSpace(req.Provider))
	if prov == "" {
		prov = "auto"
	}
	if prov == "mock" {
		return Result{}, ErrNoCredentials
	}

	callCtx, cancel := context.WithTimeout(ctx, DefaultTimeout)
	defer cancel()

	switch prov {
	case "gemini":
		key := strings.TrimSpace(req.UserAPIKey)
		if key == "" {
			return Result{}, ErrNoCredentials
		}
		raw, err := (&GeminiProvider{}).GenerateJSON(callCtx, key, req.SystemPrompt, req.UserPrompt, req.Image)
		if err != nil {
			return Result{}, err
		}
		return Result{RawJSON: raw, ProviderUsed: "gemini"}, nil
	case "openai":
		key := strings.TrimSpace(req.UserAPIKey)
		if key == "" {
			return Result{}, ErrNoCredentials
		}
		raw, err := (&OpenAIProvider{}).GenerateJSON(callCtx, key, req.SystemPrompt, req.UserPrompt, req.Image)
		if err != nil {
			return Result{}, err
		}
		return Result{RawJSON: raw, ProviderUsed: "openai"}, nil
	case "auto":
		if gKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY")); gKey != "" {
			if raw, err := (&GeminiProvider{}).GenerateJSON(callCtx, gKey, req.SystemPrompt, req.UserPrompt, req.Image); err == nil {
				return Result{RawJSON: raw, ProviderUsed: "gemini"}, nil
			}
		}
		if oKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY")); oKey != "" {
			sysOpenAI := NewSystemOpenAIProviderFromEnv()
			if raw, err := sysOpenAI.GenerateJSON(callCtx, oKey, req.SystemPrompt, req.UserPrompt, req.Image); err == nil {
				return Result{RawJSON: raw, ProviderUsed: "openai"}, nil
			}
		}
		return Result{}, ErrNoCredentials
	default:
		return Result{}, ErrNoCredentials
	}
}

func ExtractJSONObject(raw string) (map[string]any, error) {
	clean := strings.TrimSpace(raw)
	clean = strings.TrimPrefix(clean, "```json")
	clean = strings.TrimPrefix(clean, "```")
	clean = strings.TrimSuffix(clean, "```")
	clean = strings.TrimSpace(clean)
	start := strings.Index(clean, "{")
	end := strings.LastIndex(clean, "}")
	if start >= 0 && end > start {
		clean = clean[start : end+1]
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(clean), &obj); err != nil {
		return nil, err
	}
	return obj, nil
}
