package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/prompttosite/harness/internal/httpapi"
)

func TestHandlerHealthAndHMAC(t *testing.T) {
	const sec = "vercel-harness-test-secret-minimum-32-chars"
	t.Setenv("HARNESS_HMAC_SECRET", sec)

	reqHealth := httptest.NewRequest(http.MethodGet, "/internal/health", nil)
	recHealth := httptest.NewRecorder()
	Handler(recHealth, reqHealth)
	if recHealth.Code != http.StatusOK {
		t.Fatalf("expected 200 on /internal/health, got %d", recHealth.Code)
	}

	body := []byte(`{"prompt":"Tạo landing page spa","provider":"mock"}`)
	reqUnauth := httptest.NewRequest(http.MethodPost, "/internal/generate", bytes.NewReader(body))
	recUnauth := httptest.NewRecorder()
	Handler(recUnauth, reqUnauth)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without HMAC, got %d", recUnauth.Code)
	}

	ts := strconv.FormatInt(time.Now().Unix(), 10)
	reqAuth := httptest.NewRequest(http.MethodPost, "/internal/generate", bytes.NewReader(body))
	reqAuth.Header.Set("X-P2S-Timestamp", ts)
	reqAuth.Header.Set("X-P2S-User-Id", "usr_demo")
	reqAuth.Header.Set("X-P2S-Service-Signature", httpapi.SignServicePayload(sec, ts, http.MethodPost, "/internal/generate", "usr_demo", body))
	recAuth := httptest.NewRecorder()
	Handler(recAuth, reqAuth)
	if recAuth.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid HMAC, got %d (%s)", recAuth.Code, recAuth.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(recAuth.Body.Bytes(), &out); err != nil || out["success"] != true {
		t.Fatalf("expected valid JSON success=true, got %s", recAuth.Body.String())
	}
}
