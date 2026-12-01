package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestNormalizeOpenAIChatEndpoint(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"", DefaultOpenAIEndpoint, false},
		{"https://gw.example.com", "https://gw.example.com/v1/chat/completions", false},
		{"https://gw.example.com/v1", "https://gw.example.com/v1/chat/completions", false},
		{"https://gw.example.com/v1/", "https://gw.example.com/v1/chat/completions", false},
		{"https://gw.example.com/custom/chat/completions", "https://gw.example.com/custom/chat/completions", false},
		{"http://insecure.example.com/v1", "", true},
	}
	for _, tc := range cases {
		got, err := NormalizeOpenAIChatEndpoint(tc.in, false)
		if (err != nil) != tc.wantErr {
			t.Fatalf("NormalizeOpenAIChatEndpoint(%q) err=%v wantErr=%v", tc.in, err, tc.wantErr)
		}
		if !tc.wantErr && got != tc.want {
			t.Fatalf("NormalizeOpenAIChatEndpoint(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestOpenAIProvider_FallbackAndRetryResponseFormat(t *testing.T) {
	var mu sync.Mutex
	var calls []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		model, _ := req["model"].(string)
		_, hasRF := req["response_format"]

		mu.Lock()
		calls = append(calls, model+":"+func() string {
			if hasRF {
				return "rf"
			}
			return "plain"
		}())
		mu.Unlock()

		// Model 1 returns 500 -> should fallback to Model 2
		if model == "glm-5.3-flash" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		// Model 2 rejects response_format with 400 -> retries without response_format and returns fenced JSON
		if model == "deepseek-v4.1-flash-1017" && hasRF {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if model == "deepseek-v4.1-flash-1017" && !hasRF {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{
					{"message": map[string]any{"content": "```json\n{\"brandName\":\"Ban Mai\"}\n```"}},
				},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	p := &OpenAIProvider{
		BaseURL:                  srv.URL,
		Models:                   []string{"glm-5.3-flash", "deepseek-v4.1-flash-1017", "gpt-6-luna"},
		AllowInsecureHTTPForTest: true,
	}

	got, err := p.GenerateJSON(context.Background(), "gw_key_123", "sys", "user", nil)
	if err != nil {
		t.Fatalf("expected fallback to succeed, got err: %v", err)
	}
	obj, err := ExtractJSONObject(got)
	if err != nil || obj["brandName"] != "Ban Mai" {
		t.Fatalf("unexpected extracted json: %v (err=%v)", obj, err)
	}

	wantCalls := "glm-5.3-flash:rf,deepseek-v4.1-flash-1017:rf,deepseek-v4.1-flash-1017:plain"
	if strings.Join(calls, ",") != wantCalls {
		t.Fatalf("unexpected call sequence: got %q, want %q", strings.Join(calls, ","), wantCalls)
	}
}

func TestOpenAIProvider_NonJSONFallsBackToNextModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		model, _ := req["model"].(string)

		if model == "glm-5.3-flash" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{
					{"message": map[string]any{"content": "Xin loi toi khong the tra loi"}},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"content": `{"ok":true}`}},
			},
		})
	}))
	defer srv.Close()

	p := &OpenAIProvider{
		BaseURL:                  srv.URL,
		Models:                   []string{"glm-5.3-flash", "gpt-6-luna"},
		AllowInsecureHTTPForTest: true,
	}
	got, err := p.GenerateJSON(context.Background(), "gw_key", "sys", "user", nil)
	if err != nil {
		t.Fatalf("expected fallback after invalid JSON, got err: %v", err)
	}
	obj, err := ExtractJSONObject(got)
	if err != nil || obj["ok"] != true {
		t.Fatalf("expected valid JSON from fallback model, got %q (%v)", got, err)
	}
}

func TestOpenAIProvider_VisionModelPrioritizedAndBYOKIsolated(t *testing.T) {
	var seenModels []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		model, _ := req["model"].(string)
		seenModels = append(seenModels, model)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"content": `{"headline":"Anh san pham"}`}},
			},
		})
	}))
	defer srv.Close()

	t.Setenv("OPENAI_BASE_URL", srv.URL)
	t.Setenv("OPENAI_MODEL", "glm-5.3-flash,deepseek-v4.1-flash-1017")
	t.Setenv("OPENAI_VISION_MODEL", "gpt-6-luna")

	sysProvider := NewSystemOpenAIProviderFromEnv()
	sysProvider.AllowInsecureHTTPForTest = true
	_, err := sysProvider.GenerateJSON(context.Background(), "sys_key", "sys", "user", &ImageData{
		MimeType:   "image/png",
		Base64Data: "AAAA",
	})
	if err != nil {
		t.Fatalf("expected vision model to succeed: %v", err)
	}
	if len(seenModels) != 1 || seenModels[0] != "gpt-6-luna" {
		t.Fatalf("expected OPENAI_VISION_MODEL first for image input, got %v", seenModels)
	}

	// Verify BYOK OpenAIProvider{} ignores env vars and resolves to official endpoint & gpt-4o-mini
	byok := &OpenAIProvider{}
	ep, err := NormalizeOpenAIChatEndpoint(byok.BaseURL, false)
	if err != nil || ep != DefaultOpenAIEndpoint {
		t.Fatalf("BYOK endpoint mismatch: got %q (%v)", ep, err)
	}
	if gotModels := byok.resolveModels(false); len(gotModels) != 1 || gotModels[0] != DefaultOpenAIModel {
		t.Fatalf("BYOK model mismatch: got %v", gotModels)
	}
}

func TestResolveSystemOpenAICredentials_XmikeDefaults(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("XMIKE_API_KEY", "sk-xmike-test-123")
	t.Setenv("OPENAI_BASE_URL", "")
	t.Setenv("OPENAI_MODEL", "")
	t.Setenv("OPENAI_MODELS", "")
	t.Setenv("OPENAI_VISION_MODEL", "")

	key, p := ResolveSystemOpenAICredentials()
	if key != "sk-xmike-test-123" {
		t.Fatalf("expected XMIKE_API_KEY fallback, got %q", key)
	}
	ep, err := NormalizeOpenAIChatEndpoint(p.BaseURL, false)
	if err != nil || ep != "https://api.xmike.de/v1/chat/completions" {
		t.Fatalf("expected Xmike chat endpoint, got %q (%v)", ep, err)
	}
	if strings.Join(p.Models, ",") != DefaultXmikeModels {
		t.Fatalf("expected default Xmike models %q, got %v", DefaultXmikeModels, p.Models)
	}
	if p.VisionModel != "gpt-6-luna" {
		t.Fatalf("expected vision model gpt-6-luna, got %q", p.VisionModel)
	}
}
