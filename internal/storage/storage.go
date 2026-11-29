package storage

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// AssetStorage trừu tượng hóa nơi lưu trữ trang tĩnh & ảnh upload (Cloudflare R2 vs Local disk fallback).
type AssetStorage interface {
	PutObject(ctx context.Context, key string, body []byte, contentType string) (string, error)
	DeleteObject(ctx context.Context, key string) error
}

// LocalStorage lưu file tĩnh ra ổ đĩa cục bộ khi chưa cấu hình Cloudflare R2.
type LocalStorage struct {
	dir       string
	publicURL string
}

func NewLocalStorage(dir, publicURL string) (*LocalStorage, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &LocalStorage{dir: dir, publicURL: strings.TrimRight(publicURL, "/")}, nil
}

func (l *LocalStorage) PutObject(_ context.Context, key string, body []byte, _ string) (string, error) {
	clean := filepath.Clean(strings.TrimLeft(key, "/"))
	if strings.HasPrefix(clean, "..") {
		return "", fmt.Errorf("invalid storage key")
	}
	full := filepath.Join(l.dir, clean)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(full, body, 0o644); err != nil {
		return "", err
	}
	if l.publicURL != "" {
		return l.publicURL + "/" + filepath.ToSlash(clean), nil
	}
	return "/static/" + filepath.ToSlash(clean), nil
}

func (l *LocalStorage) DeleteObject(_ context.Context, key string) error {
	clean := filepath.Clean(strings.TrimLeft(key, "/"))
	if strings.HasPrefix(clean, "..") {
		return fmt.Errorf("invalid storage key")
	}
	err := os.Remove(filepath.Join(l.dir, clean))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// R2Storage đẩy file tĩnh lên Cloudflare R2 qua S3 API ký SigV4 thuần stdlib.
type R2Storage struct {
	endpoint  string
	bucket    string
	accessKey string
	secretKey string
	publicURL string
	client    *http.Client
}

func NewR2Storage(endpoint, bucket, accessKey, secretKey, publicURL string) *R2Storage {
	return &R2Storage{
		endpoint:  strings.TrimRight(endpoint, "/"),
		bucket:    bucket,
		accessKey: accessKey,
		secretKey: secretKey,
		publicURL: strings.TrimRight(publicURL, "/"),
		client:    &http.Client{Timeout: 15 * time.Second},
	}
}

func (r *R2Storage) objectURL(key string) string {
	clean := strings.TrimLeft(key, "/")
	return fmt.Sprintf("%s/%s/%s", r.endpoint, r.bucket, clean)
}

func (r *R2Storage) signRequest(req *http.Request, payload []byte) {
	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	region := "auto"
	service := "s3"

	sum := sha256.Sum256(payload)
	payloadHash := hex.EncodeToString(sum[:])

	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("Host", req.URL.Host)

	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", req.URL.Host, payloadHash, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := strings.Join([]string{
		req.Method,
		req.URL.EscapedPath(),
		req.URL.RawQuery,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	crSum := sha256.Sum256([]byte(canonicalRequest))
	credentialScope := fmt.Sprintf("%s/%s/%s/aws4_request", dateStamp, region, service)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		credentialScope,
		hex.EncodeToString(crSum[:]),
	}, "\n")

	kDate := hmacSHA256([]byte("AWS4"+r.secretKey), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, service)
	kSigning := hmacSHA256(kService, "aws4_request")
	sig := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))

	authHeader := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		r.accessKey, credentialScope, signedHeaders, sig)
	req.Header.Set("Authorization", authHeader)
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func (r *R2Storage) PutObject(ctx context.Context, key string, body []byte, contentType string) (string, error) {
	urlStr := r.objectURL(key)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, urlStr, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	r.signRequest(req, body)

	resp, err := r.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("R2 PUT %d: %s", resp.StatusCode, string(msg))
	}
	if r.publicURL != "" {
		return r.publicURL + "/" + strings.TrimLeft(key, "/"), nil
	}
	return urlStr, nil
}

func (r *R2Storage) DeleteObject(ctx context.Context, key string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, r.objectURL(key), nil)
	if err != nil {
		return err
	}
	r.signRequest(req, nil)
	resp, err := r.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode != 404 {
		return fmt.Errorf("R2 DELETE %d", resp.StatusCode)
	}
	return nil
}
