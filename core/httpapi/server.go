package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/prompttosite/harness/core/guardrails"
	"github.com/prompttosite/harness/core/llm"
	"github.com/prompttosite/harness/core/renderer"
	"github.com/prompttosite/harness/core/skills"
	"github.com/prompttosite/harness/core/storage"
	"github.com/prompttosite/harness/core/workspace"
)

type Server struct {
	Driver     workspace.WorkspaceDriver
	Storage    storage.AssetStorage
	HMACSecret string
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func newSlug() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/internal/health", s.handleHealth)
	mux.HandleFunc("/internal/generate", s.handleGenerate)
	mux.HandleFunc("/internal/generate-stage", s.handleGenerateStage)
	mux.HandleFunc("/internal/patch-block", s.handlePatchBlock)
	mux.HandleFunc("/internal/render", s.handleRender)
	mux.HandleFunc("/internal/workspaces/", s.handleWorkspaces)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "prompttosite-go-harness",
	})
}

func (s *Server) handleWorkspaces(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request body"})
		return
	}
	signedUserID, ok := VerifyServiceRequest(r, body, s.HMACSecret)
	if !ok {
		ServiceAuthError(w)
		return
	}

	// Path format: /internal/workspaces/{userId}/{projectId}[/{action}]
	rel := strings.TrimPrefix(r.URL.Path, "/internal/workspaces/")
	parts := strings.Split(strings.Trim(rel, "/"), "/")
	if len(parts) < 2 || len(parts) > 3 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "invalid workspace path"})
		return
	}
	userID, projectID := parts[0], parts[1]
	if signedUserID != userID {
		TenantForbiddenError(w)
		return
	}
	if s.Driver == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "workspace disk driver disabled in stateless mode"})
		return
	}
	action := ""
	if len(parts) == 3 {
		action = parts[2]
	}

	ctx := r.Context()

	if action == "" && r.Method == http.MethodGet {
		doc, err := s.Driver.LoadDoc(ctx, userID, projectID)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, workspace.ErrWorkspaceEmpty) {
				status = http.StatusNotFound
			} else if errors.Is(err, workspace.ErrInvalidTenantID) {
				status = http.StatusBadRequest
			}
			writeJSON(w, status, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "blockDoc": doc})
		return
	}

	if action == "" && r.Method == http.MethodPut {
		var doc workspace.BlockDocumentV2
		if err := json.Unmarshal(body, &doc); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid block document JSON"})
			return
		}
		if err := s.Driver.SaveDoc(ctx, userID, projectID, &doc); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, workspace.ErrInvalidTenantID) {
				status = http.StatusBadRequest
			}
			writeJSON(w, status, map[string]string{"error": err.Error()})
			return
		}
		html, err := s.Driver.RenderPreview(ctx, userID, projectID, workspace.BuildOptions{})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "html": html})
		return
	}

	if action == "patch-block" && r.Method == http.MethodPost {
		var req struct {
			BlockID string         `json:"blockId"`
			Variant string         `json:"variant"`
			Visible *bool          `json:"visible"`
			Props   map[string]any `json:"props"`
		}
		if err := json.Unmarshal(body, &req); err != nil || req.BlockID == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "blockId is required"})
			return
		}
		doc, err := s.Driver.PatchBlock(ctx, userID, projectID, req.BlockID, req.Props, req.Variant, req.Visible)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, workspace.ErrBlockNotFound) || errors.Is(err, workspace.ErrWorkspaceEmpty) {
				status = http.StatusNotFound
			}
			writeJSON(w, status, map[string]string{"error": err.Error()})
			return
		}
		html, _ := s.Driver.RenderPreview(ctx, userID, projectID, workspace.BuildOptions{})
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "blockDoc": doc, "html": html})
		return
	}

	if action == "reorder-blocks" && r.Method == http.MethodPost {
		var req struct {
			OrderedIDs []string `json:"orderedIds"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid orderedIds"})
			return
		}
		doc, err := s.Driver.ReorderBlocks(ctx, userID, projectID, req.OrderedIDs)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		html, _ := s.Driver.RenderPreview(ctx, userID, projectID, workspace.BuildOptions{})
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "blockDoc": doc, "html": html})
		return
	}

	if action == "build" && r.Method == http.MethodPost {
		var req struct {
			Slug              string `json:"slug"`
			LeadEndpoint      string `json:"leadEndpoint"`
			PrivacyURL        string `json:"privacyUrl"`
			HidePlatformBadge *bool  `json:"hidePlatformBadge"`
			CanonicalURL      string `json:"canonicalUrl"`
			DisablePixels     bool   `json:"disablePixels"`
		}
		_ = json.Unmarshal(body, &req)
		slug := req.Slug
		if slug == "" {
			slug = newSlug()
		}
		html, err := s.Driver.BuildStatic(ctx, userID, projectID, workspace.BuildOptions{
			LeadEndpoint:      req.LeadEndpoint,
			PrivacyUrl:        req.PrivacyURL,
			HidePlatformBadge: req.HidePlatformBadge,
			CanonicalUrl:      req.CanonicalURL,
			DisablePixels:     req.DisablePixels,
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		publicURL := ""
		if s.Storage != nil {
			key := "sites/" + slug + "/index.html"
			if u, putErr := s.Storage.PutObject(ctx, key, []byte(html), "text/html; charset=utf-8"); putErr == nil {
				publicURL = u
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"success":   true,
			"slug":      slug,
			"publicUrl": publicURL,
			"html":      html,
		})
		return
	}

	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
}

func (s *Server) handleGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 6<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request body"})
		return
	}
	if _, ok := VerifyServiceRequest(r, body, s.HMACSecret); !ok {
		ServiceAuthError(w)
		return
	}
	var req struct {
		Mode       string                   `json:"mode"`
		Prompt     string                   `json:"prompt"`
		Industry   string                   `json:"industry"`
		Provider   string                   `json:"provider"`
		UserAPIKey string                   `json:"userApiKey"`
		BrandHint  string                   `json:"brandHint"`
		ImageData  *llm.ImageData           `json:"imageData"`
		BlockDoc   renderer.BlockDocumentV2 `json:"blockDoc"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	ctx := r.Context()
	switch req.Mode {
	case "ab_variant":
		data, prov, gErr := skills.GenerateABVariant(ctx, req.Prompt, req.Provider, req.UserAPIKey, req.BlockDoc)
		if gErr != nil {
			status := http.StatusInternalServerError
			if errors.Is(gErr, guardrails.ErrUnsafePrompt) || errors.Is(gErr, guardrails.ErrPromptTooLong) {
				status = http.StatusUnprocessableEntity
			}
			writeJSON(w, status, map[string]string{"error": gErr.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "provider": prov, "data": data})
	case "marketing_kit":
		data, prov, gErr := skills.GenerateMarketingKit(ctx, req.Prompt, req.Provider, req.UserAPIKey, req.BlockDoc)
		if gErr != nil {
			status := http.StatusInternalServerError
			if errors.Is(gErr, guardrails.ErrUnsafePrompt) || errors.Is(gErr, guardrails.ErrPromptTooLong) {
				status = http.StatusUnprocessableEntity
			}
			writeJSON(w, status, map[string]string{"error": gErr.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"success": true, "provider": prov, "data": data})
	default:
		out, gErr := skills.GenerateAIDA(ctx, skills.GenerateInput{
			Prompt:     req.Prompt,
			Industry:   req.Industry,
			Provider:   req.Provider,
			UserAPIKey: req.UserAPIKey,
			BrandHint:  req.BrandHint,
			Image:      req.ImageData,
		})
		if gErr != nil {
			status := http.StatusInternalServerError
			if errors.Is(gErr, guardrails.ErrUnsafePrompt) || errors.Is(gErr, guardrails.ErrPromptTooLong) {
				status = http.StatusUnprocessableEntity
			} else if errors.Is(gErr, guardrails.ErrPromptLeakDetected) {
				status = http.StatusUnprocessableEntity
			}
			writeJSON(w, status, map[string]string{"error": gErr.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"success":  true,
			"industry": out.Industry,
			"blockDoc": out.BlockDoc,
			"html":     out.HTML,
			"provider": out.ProviderUsed,
			"notice":   out.Notice,
		})
	}
}

func (s *Server) handleGenerateStage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 6<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request body"})
		return
	}
	if _, ok := VerifyServiceRequest(r, body, s.HMACSecret); !ok {
		ServiceAuthError(w)
		return
	}
	var req struct {
		Stage      string                    `json:"stage"`
		Prompt     string                    `json:"prompt"`
		Industry   string                    `json:"industry"`
		Provider   string                    `json:"provider"`
		UserAPIKey string                    `json:"userApiKey"`
		BrandHint  string                    `json:"brandHint"`
		ImageData  *llm.ImageData            `json:"imageData"`
		BlockDoc   *renderer.BlockDocumentV2 `json:"blockDoc"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	out, gErr := skills.GenerateStage(r.Context(), skills.GenerateStageInput{
		Stage:      req.Stage,
		Prompt:     req.Prompt,
		Industry:   req.Industry,
		Provider:   req.Provider,
		UserAPIKey: req.UserAPIKey,
		BrandHint:  req.BrandHint,
		Image:      req.ImageData,
		BlockDoc:   req.BlockDoc,
	})
	if gErr != nil {
		status := http.StatusInternalServerError
		if errors.Is(gErr, guardrails.ErrUnsafePrompt) || errors.Is(gErr, guardrails.ErrPromptTooLong) || errors.Is(gErr, guardrails.ErrPromptLeakDetected) {
			status = http.StatusUnprocessableEntity
		} else if strings.Contains(gErr.Error(), "giai đoạn không hợp lệ") {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, map[string]string{"error": gErr.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success":         true,
		"stage":           out.Stage,
		"industry":        out.Industry,
		"blockDoc":        out.BlockDoc,
		"updatedBlockIds": out.UpdatedBlockIDs,
		"blocksHtml":      out.BlocksHTML,
		"shellHtml":       out.ShellHTML,
		"provider":        out.ProviderUsed,
		"notice":          out.Notice,
	})
}

func (s *Server) handlePatchBlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request body"})
		return
	}
	if _, ok := VerifyServiceRequest(r, body, s.HMACSecret); !ok {
		ServiceAuthError(w)
		return
	}
	var req struct {
		BlockDoc    renderer.BlockDocumentV2 `json:"blockDoc"`
		BlockID     string                   `json:"blockId"`
		Prompt      string                   `json:"prompt"`
		QuickAction string                   `json:"quickAction"`
		Provider    string                   `json:"provider"`
		UserAPIKey  string                   `json:"userApiKey"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	doc, html, prov, pErr := skills.PatchBlock(r.Context(), skills.PatchBlockInput{
		BlockDoc:    req.BlockDoc,
		BlockID:     req.BlockID,
		Prompt:      req.Prompt,
		QuickAction: req.QuickAction,
		Provider:    req.Provider,
		UserAPIKey:  req.UserAPIKey,
	})
	if pErr != nil {
		status := http.StatusBadRequest
		if errors.Is(pErr, guardrails.ErrUnsafePrompt) || errors.Is(pErr, guardrails.ErrPromptTooLong) || errors.Is(pErr, guardrails.ErrPromptLeakDetected) {
			status = http.StatusUnprocessableEntity
		}
		writeJSON(w, status, map[string]string{"error": pErr.Error()})
		return
	}
	blockHTML := ""
	for _, b := range doc.Blocks {
		if b.ID == req.BlockID {
			blockHTML = renderer.RenderSingleBlockHTML(b, doc, renderer.RenderOptions{DisablePixels: true})
			break
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success":   true,
		"blockId":   req.BlockID,
		"blockDoc":  doc,
		"html":      html,
		"blockHtml": blockHTML,
		"provider":  prov,
	})
}

func (s *Server) handleRender(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad request body"})
		return
	}
	if _, ok := VerifyServiceRequest(r, body, s.HMACSecret); !ok {
		ServiceAuthError(w)
		return
	}
	var req struct {
		BlockDoc renderer.BlockDocumentV2 `json:"blockDoc"`
		Options  struct {
			EditMode          bool   `json:"editMode"`
			ReadOnly          bool   `json:"readOnly"`
			LeadEndpoint      string `json:"leadEndpoint"`
			PrivacyURL        string `json:"privacyUrl"`
			HidePlatformBadge *bool  `json:"hidePlatformBadge"`
			CanonicalURL      string `json:"canonicalUrl"`
			DisablePixels     bool   `json:"disablePixels"`
		} `json:"options"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	html := renderer.RenderBlockDocumentHTML(req.BlockDoc, renderer.RenderOptions{
		EditMode:          req.Options.EditMode,
		ReadOnly:          req.Options.ReadOnly,
		LeadEndpoint:      req.Options.LeadEndpoint,
		PrivacyURL:        req.Options.PrivacyURL,
		HidePlatformBadge: req.Options.HidePlatformBadge,
		CanonicalURL:      req.Options.CanonicalURL,
		DisablePixels:     req.Options.DisablePixels,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"html":    html,
	})
}
