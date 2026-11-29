package httpapi

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

const testSecret = "super-secret-hmac-key-at-least-32-chars-long"

func TestVerifyServiceRequest(t *testing.T) {
	body := []byte(`{"prompt":"test"}`)
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	path := "/internal/workspaces/user_1/proj_1/build"

	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("X-P2S-Timestamp", ts)
	req.Header.Set("X-P2S-User-Id", "user_1")
	req.Header.Set("X-P2S-Service-Signature", SignServicePayload(testSecret, ts, http.MethodPost, path, "user_1", body))

	uid, ok := VerifyServiceRequest(req, body, testSecret)
	if !ok || uid != "user_1" {
		t.Fatalf("expected valid HMAC verification, got ok=%v uid=%q", ok, uid)
	}

	// Empty or short secret must fail closed
	if _, ok := VerifyServiceRequest(req, body, ""); ok {
		t.Fatal("expected empty secret to fail closed")
	}
	if _, ok := VerifyServiceRequest(req, body, "short-secret"); ok {
		t.Fatal("expected short secret to fail closed")
	}

	// Expired timestamp (>60s) must fail
	expiredTS := strconv.FormatInt(time.Now().Add(-120*time.Second).Unix(), 10)
	reqExp := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	reqExp.Header.Set("X-P2S-Timestamp", expiredTS)
	reqExp.Header.Set("X-P2S-User-Id", "user_1")
	reqExp.Header.Set("X-P2S-Service-Signature", SignServicePayload(testSecret, expiredTS, http.MethodPost, path, "user_1", body))
	if _, ok := VerifyServiceRequest(reqExp, body, testSecret); ok {
		t.Fatal("expected expired timestamp to fail")
	}

	// Invalid signature must fail
	reqBad := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	reqBad.Header.Set("X-P2S-Timestamp", ts)
	reqBad.Header.Set("X-P2S-User-Id", "user_1")
	reqBad.Header.Set("X-P2S-Service-Signature", "deadbeef")
	if _, ok := VerifyServiceRequest(reqBad, body, testSecret); ok {
		t.Fatal("expected invalid signature to fail")
	}
}

func TestTenantMismatchReturns403(t *testing.T) {
	srv := &Server{HMACSecret: testSecret}
	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	body := []byte(`{}`)
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	path := "/internal/workspaces/user_victim/proj_1/build"

	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("X-P2S-Timestamp", ts)
	req.Header.Set("X-P2S-User-Id", "user_attacker")
	req.Header.Set("X-P2S-Service-Signature", SignServicePayload(testSecret, ts, http.MethodPost, path, "user_attacker", body))

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for tenant mismatch, got %d", rec.Code)
	}
}
