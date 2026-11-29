package workspace

import (
	"context"
	"encoding/json"

	"github.com/prompttosite/harness/internal/renderer"
)

type BlockItem struct {
	ID      string         `json:"id"`
	Type    string         `json:"type"`
	Variant string         `json:"variant"`
	Visible bool           `json:"visible"`
	Props   map[string]any `json:"props"`
}

type BlockTheme struct {
	BrandName         string `json:"brandName"`
	PrimaryColorHex   string `json:"primaryColorHex"`
	AccentColorHex    string `json:"accentColorHex"`
	FontFamily        string `json:"fontFamily,omitempty"`
	HidePlatformBadge bool   `json:"hidePlatformBadge,omitempty"`
}

type BlockDocumentV2 struct {
	SchemaVersion int                       `json:"schemaVersion"`
	Theme         BlockTheme                `json:"theme"`
	Blocks        []BlockItem               `json:"blocks"`
	Marketing     *renderer.MarketingConfig `json:"marketing,omitempty"`
}

type BuildOptions struct {
	EditMode          bool
	LeadEndpoint      string
	PrivacyUrl        string
	HidePlatformBadge *bool
	CanonicalUrl      string
	DisablePixels     bool
}

// WorkspaceDriver trừu tượng hóa nơi lưu trữ & thực thi workspace theo từng tenant.
// Hiện tại dùng LocalTenantFS; có thể thay bằng DockerTenantContainer mà không đổi tầng HTTP/MCP.
type WorkspaceDriver interface {
	LoadDoc(ctx context.Context, userID, projectID string) (*BlockDocumentV2, error)
	SaveDoc(ctx context.Context, userID, projectID string, doc *BlockDocumentV2) error
	PatchBlock(ctx context.Context, userID, projectID, blockID string, props map[string]any, variant string, visible *bool) (*BlockDocumentV2, error)
	ReorderBlocks(ctx context.Context, userID, projectID string, orderedIDs []string) (*BlockDocumentV2, error)
	RenderPreview(ctx context.Context, userID, projectID string, opts BuildOptions) (string, error)
	BuildStatic(ctx context.Context, userID, projectID string, opts BuildOptions) (string, error)
}

func cloneDoc(doc *BlockDocumentV2) (*BlockDocumentV2, error) {
	b, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	var out BlockDocumentV2
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
