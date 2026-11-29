package mcp

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/prompttosite/harness/internal/storage"
	"github.com/prompttosite/harness/internal/workspace"
)

const ProtocolVersion = "2024-11-05"

type TokenVerifier interface {
	VerifyToken(ctx context.Context, bearerToken string) (userID string, defaultProjectID string, ok bool)
}

// StudioTokenVerifier xác thực token p2s_... thông qua endpoint nội bộ của Next.js Studio kèm cache 30s.
type StudioTokenVerifier struct {
	StudioBaseURL string
	HMACSecret    string
	Client        *http.Client
	mu            sync.Mutex
	cache         map[string]cachedAuth
}

type cachedAuth struct {
	userID    string
	projectID string
	expiresAt time.Time
}

func NewStudioTokenVerifier(studioBaseURL, hmacSecret string) *StudioTokenVerifier {
	return &StudioTokenVerifier{
		StudioBaseURL: strings.TrimRight(studioBaseURL, "/"),
		HMACSecret:    hmacSecret,
		Client:        &http.Client{Timeout: 5 * time.Second},
		cache:         make(map[string]cachedAuth),
	}
}

func (v *StudioTokenVerifier) VerifyToken(ctx context.Context, bearerToken string) (string, string, bool) {
	if !strings.HasPrefix(bearerToken, "p2s_") || v.StudioBaseURL == "" {
		return "", "", false
	}
	v.mu.Lock()
	if c, ok := v.cache[bearerToken]; ok && time.Now().Before(c.expiresAt) {
		v.mu.Unlock()
		return c.userID, c.projectID, true
	}
	v.mu.Unlock()

	payload, _ := json.Marshal(map[string]string{"token": bearerToken})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.StudioBaseURL+"/api/mcp/verify-token", bytes.NewReader(payload))
	if err != nil {
		return "", "", false
	}
	req.Header.Set("Content-Type", "application/json")
	if v.HMACSecret != "" {
		req.Header.Set("X-P2S-Internal-Key", v.HMACSecret)
	}
	resp, err := v.Client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return "", "", false
	}
	defer resp.Body.Close()
	var out struct {
		Valid     bool   `json:"valid"`
		UserID    string `json:"userId"`
		ProjectID string `json:"projectId"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || !out.Valid || out.UserID == "" {
		return "", "", false
	}

	v.mu.Lock()
	v.cache[bearerToken] = cachedAuth{
		userID:    out.UserID,
		projectID: out.ProjectID,
		expiresAt: time.Now().Add(30 * time.Second),
	}
	v.mu.Unlock()
	return out.UserID, out.ProjectID, true
}

type Server struct {
	Driver        workspace.WorkspaceDriver
	Storage       storage.AssetStorage
	Verifier      TokenVerifier
	StudioBaseURL string
	HMACSecret    string

	rlMu      sync.Mutex
	rlWindows map[string][]time.Time
}

func NewServer(driver workspace.WorkspaceDriver, store storage.AssetStorage, verifier TokenVerifier, studioBaseURL, hmacSecret string) *Server {
	return &Server{
		Driver:        driver,
		Storage:       store,
		Verifier:      verifier,
		StudioBaseURL: strings.TrimRight(studioBaseURL, "/"),
		HMACSecret:    hmacSecret,
		rlWindows:     make(map[string][]time.Time),
	}
}

func (s *Server) allowRate(key string, maxPerMin int) bool {
	now := time.Now()
	cutoff := now.Add(-time.Minute)
	s.rlMu.Lock()
	defer s.rlMu.Unlock()
	prev := s.rlWindows[key]
	kept := make([]time.Time, 0, len(prev)+1)
	for _, t := range prev {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= maxPerMin {
		s.rlWindows[key] = kept
		return false
	}
	kept = append(kept, now)
	s.rlWindows[key] = kept
	return true
}

type rpcRequest struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      any            `json:"id"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params"`
}

func (s *Server) HandleHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":          "online",
			"name":            "PromptToSite Go Native Harness MCP",
			"protocolVersion": ProtocolVersion,
			"tools":           mcpTools(),
		})
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	raw, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	var req rpcRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		writeRPCError(w, nil, -32700, "Parse error", http.StatusBadRequest)
		return
	}
	if req.JSONRPC == "" {
		req.JSONRPC = "2.0"
	}

	authHeader := r.Header.Get("Authorization")
	bearer := ""
	if len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
		bearer = strings.TrimSpace(authHeader[7:])
	}
	if bearer == "" || s.Verifier == nil {
		writeRPCError(w, req.ID, -32001, "Unauthorized: Thiếu API Token Bearer p2s_...", http.StatusUnauthorized)
		return
	}
	userID, defaultProjID, ok := s.Verifier.VerifyToken(r.Context(), bearer)
	if !ok {
		writeRPCError(w, req.ID, -32001, "Unauthorized: API Token không hợp lệ hoặc đã bị thu hồi.", http.StatusUnauthorized)
		return
	}
	if !s.allowRate(bearer, 60) {
		writeRPCError(w, req.ID, -32002, "Rate limit exceeded: tối đa 60 yêu cầu/phút.", http.StatusTooManyRequests)
		return
	}

	if strings.HasPrefix(req.Method, "notifications/") {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	switch req.Method {
	case "initialize":
		writeRPCResult(w, req.ID, map[string]any{
			"protocolVersion": ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "PromptToSite Go Native Harness", "version": "2.0.0"},
		})
	case "ping":
		writeRPCResult(w, req.ID, map[string]any{})
	case "tools/list":
		writeRPCResult(w, req.ID, map[string]any{"tools": mcpTools()})
	case "tools/call":
		toolName, _ := req.Params["name"].(string)
		args, _ := req.Params["arguments"].(map[string]any)
		if args == nil {
			args = map[string]any{}
		}
		res, ok := s.callTool(r.Context(), toolName, args, userID, defaultProjID)
		if !ok {
			writeRPCError(w, req.ID, -32602, fmt.Sprintf("Không tìm thấy tool '%s'", toolName), http.StatusOK)
			return
		}
		writeRPCResult(w, req.ID, res)
	default:
		writeRPCError(w, req.ID, -32601, fmt.Sprintf("Phương thức '%s' chưa được hỗ trợ", req.Method), http.StatusOK)
	}
}

func (s *Server) callTool(ctx context.Context, name string, args map[string]any, userID, defaultProjID string) (map[string]any, bool) {
	projectID, _ := args["projectId"].(string)
	if strings.TrimSpace(projectID) == "" {
		projectID = defaultProjID
	}
	if strings.TrimSpace(projectID) == "" {
		projectID = "proj_default"
	}

	switch name {
	case "list_blocks":
		doc, err := s.Driver.LoadDoc(ctx, userID, projectID)
		if err != nil {
			return textErr(err.Error()), true
		}
		summary := make([]map[string]any, 0, len(doc.Blocks))
		for _, b := range doc.Blocks {
			summary = append(summary, map[string]any{
				"id":      b.ID,
				"type":    b.Type,
				"variant": b.Variant,
				"visible": b.Visible,
			})
		}
		return textOK(map[string]any{"projectId": projectID, "theme": doc.Theme, "blocks": summary}), true

	case "read_block":
		blockID, _ := args["blockId"].(string)
		doc, err := s.Driver.LoadDoc(ctx, userID, projectID)
		if err != nil {
			return textErr(err.Error()), true
		}
		for _, b := range doc.Blocks {
			if b.ID == blockID {
				return textOK(b), true
			}
		}
		return textErr("Không tìm thấy blockId: " + blockID), true

	case "patch_block":
		blockID, _ := args["blockId"].(string)
		variant, _ := args["variant"].(string)
		props, _ := args["props"].(map[string]any)
		var visPtr *bool
		if v, exists := args["visible"].(bool); exists {
			visPtr = &v
		}
		doc, err := s.Driver.PatchBlock(ctx, userID, projectID, blockID, props, variant, visPtr)
		if err != nil {
			return textErr(err.Error()), true
		}
		s.syncDocToStudio(ctx, userID, projectID, doc)
		return textOK(map[string]any{
			"status":    "success",
			"projectId": projectID,
			"blockId":   blockID,
			"message":   "Đã cập nhật block trong workspace Go Harness.",
		}), true

	case "reorder_blocks":
		rawIDs, _ := args["orderedIds"].([]any)
		ids := make([]string, 0, len(rawIDs))
		for _, item := range rawIDs {
			if str, ok := item.(string); ok && str != "" {
				ids = append(ids, str)
			}
		}
		doc, err := s.Driver.ReorderBlocks(ctx, userID, projectID, ids)
		if err != nil {
			return textErr(err.Error()), true
		}
		s.syncDocToStudio(ctx, userID, projectID, doc)
		return textOK(map[string]any{"status": "success", "projectId": projectID}), true

	case "preview_page":
		html, err := s.Driver.RenderPreview(ctx, userID, projectID, workspace.BuildOptions{})
		if err != nil {
			return textErr(err.Error()), true
		}
		return textOK(map[string]any{"status": "success", "projectId": projectID, "htmlBytes": len(html)}), true

	case "deploy_site":
		slugBytes := make([]byte, 4)
		_, _ = rand.Read(slugBytes)
		slug := hex.EncodeToString(slugBytes)
		leadEndpoint := "/api/leads?site=" + slug
		privacyURL := "/s/" + slug + "/chinh-sach"
		if s.StudioBaseURL != "" {
			leadEndpoint = s.StudioBaseURL + leadEndpoint
			privacyURL = s.StudioBaseURL + privacyURL
		}
		html, err := s.Driver.BuildStatic(ctx, userID, projectID, workspace.BuildOptions{
			LeadEndpoint: leadEndpoint,
			PrivacyUrl:   privacyURL,
		})
		if err != nil {
			return textErr(err.Error()), true
		}
		publicURL := ""
		if s.Storage != nil {
			if u, putErr := s.Storage.PutObject(ctx, "sites/"+slug+"/index.html", []byte(html), "text/html; charset=utf-8"); putErr == nil {
				publicURL = u
			}
		}
		s.syncPublishToStudio(ctx, userID, projectID, slug, html)
		return textOK(map[string]any{
			"status":    "success",
			"slug":      slug,
			"publicUrl": publicURL,
			"studioUrl": s.StudioBaseURL + "/s/" + slug,
		}), true

	default:
		return nil, false
	}
}

func (s *Server) syncDocToStudio(ctx context.Context, userID, projectID string, doc *workspace.BlockDocumentV2) {
	if s.StudioBaseURL == "" {
		return
	}
	payload, _ := json.Marshal(map[string]any{"userId": userID, "projectId": projectID, "blockDoc": doc})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.StudioBaseURL+"/api/mcp/sync", bytes.NewReader(payload))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if s.HMACSecret != "" {
		req.Header.Set("X-P2S-Internal-Key", s.HMACSecret)
	}
	resp, err := http.DefaultClient.Do(req)
	if err == nil && resp != nil {
		resp.Body.Close()
	}
}

func (s *Server) syncPublishToStudio(ctx context.Context, userID, projectID, slug, html string) {
	if s.StudioBaseURL == "" {
		return
	}
	payload, _ := json.Marshal(map[string]any{"userId": userID, "projectId": projectID, "slug": slug, "html": html})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.StudioBaseURL+"/api/mcp/sync", bytes.NewReader(payload))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if s.HMACSecret != "" {
		req.Header.Set("X-P2S-Internal-Key", s.HMACSecret)
	}
	resp, err := http.DefaultClient.Do(req)
	if err == nil && resp != nil {
		resp.Body.Close()
	}
}

func mcpTools() []map[string]any {
	return []map[string]any{
		{"name": "list_blocks", "description": "Liệt kê 9 khối hiện có của Landing Page trong workspace.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"projectId": map[string]any{"type": "string"}}}},
		{"name": "read_block", "description": "Đọc chi tiết props và variant của 1 khối theo blockId.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"projectId": map[string]any{"type": "string"}, "blockId": map[string]any{"type": "string"}}, "required": []string{"blockId"}}},
		{"name": "patch_block", "description": "Cập nhật nội dung props, variant hoặc bật/tắt visible cho 1 khối.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"projectId": map[string]any{"type": "string"}, "blockId": map[string]any{"type": "string"}, "variant": map[string]any{"type": "string"}, "visible": map[string]any{"type": "boolean"}, "props": map[string]any{"type": "object"}}, "required": []string{"blockId"}}},
		{"name": "reorder_blocks", "description": "Sắp xếp lại thứ tự các khối theo mảng orderedIds.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"projectId": map[string]any{"type": "string"}, "orderedIds": map[string]any{"type": "array", "items": map[string]any{"type": "string"}}}, "required": []string{"orderedIds"}}},
		{"name": "preview_page", "description": "Dựng nhanh HTML xem trước từ workspace hiện tại.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"projectId": map[string]any{"type": "string"}}}},
		{"name": "deploy_site", "description": "Build trang tĩnh và xuất bản lên Cloudflare R2 / Studio.", "inputSchema": map[string]any{"type": "object", "properties": map[string]any{"projectId": map[string]any{"type": "string"}}}},
	}
}

func textOK(v any) map[string]any {
	b, _ := json.MarshalIndent(v, "", "  ")
	return map[string]any{"content": []map[string]any{{"type": "text", "text": string(b)}}}
}

func textErr(msg string) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": msg}}, "isError": true}
}

func writeRPCResult(w http.ResponseWriter, id, result any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
}

func writeRPCError(w http.ResponseWriter, id any, code int, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"error":   map[string]any{"code": code, "message": message},
	})
}
