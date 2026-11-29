package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const MinHMACSecretLen = 32

var safeUserIDRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

func IsValidUserID(userID string) bool {
	return safeUserIDRe.MatchString(userID)
}

func SignServicePayload(secret, timestamp, method, escapedPath, userID string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "\n" + method + "\n" + escapedPath + "\n" + userID + "\n"))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyServiceRequest xác thực fail-closed HMAC-SHA256 + timestamp (±60s) + X-P2S-User-Id.
func VerifyServiceRequest(r *http.Request, body []byte, secret string) (string, bool) {
	if len(secret) < MinHMACSecretLen {
		return "", false
	}
	tsStr := strings.TrimSpace(r.Header.Get("X-P2S-Timestamp"))
	sigHex := strings.TrimSpace(r.Header.Get("X-P2S-Service-Signature"))
	userID := strings.TrimSpace(r.Header.Get("X-P2S-User-Id"))
	if tsStr == "" || sigHex == "" || !IsValidUserID(userID) {
		return "", false
	}
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return "", false
	}
	if math.Abs(float64(time.Now().Unix()-ts)) > 60 {
		return "", false
	}
	escapedPath := r.URL.EscapedPath()
	expected := SignServicePayload(secret, tsStr, r.Method, escapedPath, userID, body)
	sigBytes, err1 := hex.DecodeString(sigHex)
	expBytes, err2 := hex.DecodeString(expected)
	if err1 != nil || err2 != nil || len(sigBytes) != len(expBytes) {
		return "", false
	}
	if !hmac.Equal(sigBytes, expBytes) {
		return "", false
	}
	return userID, true
}

func VerifyBearerFallback(r *http.Request, secret string) bool {
	if len(secret) < MinHMACSecretLen {
		return false
	}
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		tok := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		return hmac.Equal([]byte(tok), []byte(secret))
	}
	return false
}

func ServiceAuthError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = fmt.Fprint(w, `{"error":"Unauthorized service request"}`)
}

func TenantForbiddenError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	_, _ = fmt.Fprint(w, `{"error":"Forbidden: tenant mismatch"}`)
}
