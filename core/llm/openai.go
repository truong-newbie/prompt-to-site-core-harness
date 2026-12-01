package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	DefaultOpenAIEndpoint       = "https://api.openai.com/v1/chat/completions"
	DefaultXmikeBaseURL         = "https://api.xmike.de/v1"
	DefaultXmikeModels          = "gpt-6-luna,glm-5.3-flash"
	DefaultOpenAIModel          = "gpt-4o-mini"
	DefaultOpenAIAttemptTimeout = 20 * time.Second
)

type OpenAIProvider struct {
	Client                   *http.Client
	BaseURL                  string
	Models                   []string
	VisionModel              string
	AllowInsecureHTTPForTest bool
}

func (o *OpenAIProvider) Name() string { return "openai" }

// ParseModelList tách chuỗi model phân cách bằng dấu phẩy, loại bỏ trùng lặp theo đúng thứ tự.
func ParseModelList(raw string) []string {
	parts := strings.Split(raw, ",")
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		m := strings.TrimSpace(p)
		if m == "" {
			continue
		}
		if _, ok := seen[m]; ok {
			continue
		}
		seen[m] = struct{}{}
		out = append(out, m)
	}
	return out
}

// NormalizeOpenAIChatEndpoint chuẩn hóa Base URL về đường dẫn /v1/chat/completions và bắt buộc HTTPS (trừ test nội bộ).
func NormalizeOpenAIChatEndpoint(raw string, allowHTTP bool) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return DefaultOpenAIEndpoint, nil
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("OPENAI_BASE_URL không hợp lệ")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && !(allowHTTP && scheme == "http") {
		return "", fmt.Errorf("OPENAI_BASE_URL phải sử dụng https://")
	}
	if strings.TrimSpace(u.Host) == "" {
		return "", fmt.Errorf("OPENAI_BASE_URL thiếu tên miền")
	}
	p := strings.TrimRight(u.Path, "/")
	switch {
	case strings.HasSuffix(p, "/chat/completions"):
		u.Path = p
	case strings.HasSuffix(p, "/v1"):
		u.Path = p + "/chat/completions"
	case p == "":
		u.Path = "/v1/chat/completions"
	default:
		u.Path = p + "/v1/chat/completions"
	}
	return u.String(), nil
}

// NewSystemOpenAIProviderFromEnv đọc cấu hình AI Gateway / XmikeAPI / OpenAI từ biến môi trường cho nhánh AI hệ thống.
func NewSystemOpenAIProviderFromEnv() *OpenAIProvider {
	_, provider := ResolveSystemOpenAICredentials()
	return provider
}

// ResolveSystemOpenAICredentials ưu tiên OPENAI_API_KEY, fallback XMIKE_API_KEY và tự gắn BaseURL Xmike khi dùng XMIKE_API_KEY.
func ResolveSystemOpenAICredentials() (string, *OpenAIProvider) {
	openAIKey := strings.TrimSpace(os.Getenv("OPENAI_API_KEY"))
	xmikeKey := strings.TrimSpace(os.Getenv("XMIKE_API_KEY"))
	apiKey := openAIKey
	usingXmikeKey := false
	if apiKey == "" && xmikeKey != "" {
		apiKey = xmikeKey
		usingXmikeKey = true
	}

	baseURL := strings.TrimSpace(os.Getenv("OPENAI_BASE_URL"))
	if baseURL == "" && usingXmikeKey {
		baseURL = DefaultXmikeBaseURL
	}

	rawModels := strings.TrimSpace(os.Getenv("OPENAI_MODEL"))
	if rawModels == "" {
		rawModels = strings.TrimSpace(os.Getenv("OPENAI_MODELS"))
	}
	models := ParseModelList(rawModels)
	if len(models) == 0 {
		if usingXmikeKey || strings.Contains(strings.ToLower(baseURL), "xmike.de") {
			models = ParseModelList(DefaultXmikeModels)
		} else {
			models = []string{DefaultOpenAIModel}
		}
	}

	visionModel := strings.TrimSpace(os.Getenv("OPENAI_VISION_MODEL"))
	if visionModel == "" && (usingXmikeKey || strings.Contains(strings.ToLower(baseURL), "xmike.de")) {
		visionModel = "gpt-6-luna"
	}

	return apiKey, &OpenAIProvider{
		BaseURL:     baseURL,
		Models:      models,
		VisionModel: visionModel,
	}
}

func (o *OpenAIProvider) resolveModels(hasImage bool) []string {
	base := o.Models
	if len(base) == 0 {
		base = []string{DefaultOpenAIModel}
	}
	vision := strings.TrimSpace(o.VisionModel)
	if !hasImage || vision == "" {
		return base
	}
	out := make([]string, 0, len(base)+1)
	seen := map[string]struct{}{vision: {}}
	out = append(out, vision)
	for _, m := range base {
		m = strings.TrimSpace(m)
		if m == "" {
			continue
		}
		if _, ok := seen[m]; ok {
			continue
		}
		seen[m] = struct{}{}
		out = append(out, m)
	}
	return out
}

type chatHTTPStatusError struct {
	status int
}

func (e *chatHTTPStatusError) Error() string {
	return fmt.Sprintf("openai HTTP %d", e.status)
}

func (o *OpenAIProvider) callModel(
	ctx context.Context,
	client *http.Client,
	endpoint string,
	apiKey string,
	model string,
	systemPrompt string,
	userPrompt string,
	image *ImageData,
	withResponseFormat bool,
) (string, error) {
	var userContent any = userPrompt
	if image != nil && image.Base64Data != "" && image.MimeType != "" {
		userContent = []map[string]any{
			{"type": "text", "text": userPrompt},
			{"type": "image_url", "image_url": map[string]any{
				"url": fmt.Sprintf("data:%s;base64,%s", image.MimeType, image.Base64Data),
			}},
		}
	}

	payload := map[string]any{
		"model": model,
		"messages": []map[string]any{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userContent},
		},
		"temperature": 0.7,
	}
	if withResponseFormat {
		payload["response_format"] = map[string]any{"type": "json_object"}
	}
	bodyBytes, _ := json.Marshal(payload)

	attemptCtx, cancel := context.WithTimeout(ctx, DefaultOpenAIAttemptTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(attemptCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode != http.StatusOK {
		return "", &chatHTTPStatusError{status: resp.StatusCode}
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", fmt.Errorf("empty openai response")
	}
	return parsed.Choices[0].Message.Content, nil
}

func (o *OpenAIProvider) GenerateJSON(ctx context.Context, apiKey, systemPrompt, userPrompt string, image *ImageData) (string, error) {
	endpoint, err := NormalizeOpenAIChatEndpoint(o.BaseURL, o.AllowInsecureHTTPForTest)
	if err != nil {
		return "", err
	}

	client := o.Client
	if client == nil {
		client = &http.Client{Timeout: DefaultOpenAIAttemptTimeout}
	}

	hasImage := image != nil && image.Base64Data != "" && image.MimeType != ""
	models := o.resolveModels(hasImage)

	var lastErr error
	for _, model := range models {
		if ctx.Err() != nil {
			lastErr = ctx.Err()
			break
		}

		content, err := o.callModel(ctx, client, endpoint, apiKey, model, systemPrompt, userPrompt, image, true)
		if err != nil {
			if statusErr, ok := err.(*chatHTTPStatusError); ok && (statusErr.status == http.StatusBadRequest || statusErr.status == http.StatusUnprocessableEntity) {
				content, err = o.callModel(ctx, client, endpoint, apiKey, model, systemPrompt, userPrompt, image, false)
			}
		}
		if err != nil {
			lastErr = err
			continue
		}

		obj, jsonErr := ExtractJSONObject(content)
		if jsonErr != nil || len(obj) == 0 {
			lastErr = fmt.Errorf("model %s trả về dữ liệu không phải JSON hợp lệ", model)
			continue
		}
		return content, nil
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("openai unavailable")
	}
	return "", lastErr
}
