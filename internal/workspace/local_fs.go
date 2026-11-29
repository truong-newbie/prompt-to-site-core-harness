package workspace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/prompttosite/harness/internal/renderer"
)

var (
	ErrInvalidTenantID = errors.New("invalid userId or projectId")
	ErrWorkspaceEmpty  = errors.New("workspace not found")
	ErrBlockNotFound   = errors.New("block not found")
	safeIDRe           = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
)

// LocalTenantFS cô lập mỗi tenant vào <dataRoot>/tenants/<userId>/<projectId>
// với kiểm tra path traversal nghiêm ngặt và khóa mutex theo workspace.
type LocalTenantFS struct {
	dataRoot string
	locksMu  sync.Mutex
	locks    map[string]*sync.Mutex
}

func NewLocalTenantFS(dataRoot string) (*LocalTenantFS, error) {
	absRoot, err := filepath.Abs(dataRoot)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(absRoot, "tenants"), 0o755); err != nil {
		return nil, err
	}
	return &LocalTenantFS{
		dataRoot: absRoot,
		locks:    make(map[string]*sync.Mutex),
	}, nil
}

func (l *LocalTenantFS) lockFor(userID, projectID string) *sync.Mutex {
	key := userID + "/" + projectID
	l.locksMu.Lock()
	defer l.locksMu.Unlock()
	if mu, ok := l.locks[key]; ok {
		return mu
	}
	mu := &sync.Mutex{}
	l.locks[key] = mu
	return mu
}

func (l *LocalTenantFS) tenantDir(userID, projectID string) (string, error) {
	if !safeIDRe.MatchString(userID) || !safeIDRe.MatchString(projectID) {
		return "", ErrInvalidTenantID
	}
	tenantsBase := filepath.Join(l.dataRoot, "tenants")
	candidate := filepath.Clean(filepath.Join(tenantsBase, userID, projectID))
	prefix := tenantsBase + string(os.PathSeparator)
	if !strings.HasPrefix(candidate, prefix) {
		return "", ErrInvalidTenantID
	}
	return candidate, nil
}

func toRendererDoc(doc *BlockDocumentV2) renderer.BlockDocumentV2 {
	blocks := make([]renderer.BlockItem, len(doc.Blocks))
	for i, b := range doc.Blocks {
		blocks[i] = renderer.BlockItem{
			ID:      b.ID,
			Type:    b.Type,
			Variant: b.Variant,
			Visible: b.Visible,
			Props:   b.Props,
		}
	}
	return renderer.BlockDocumentV2{
		SchemaVersion: 2,
		Theme: renderer.BlockTheme{
			BrandName:         doc.Theme.BrandName,
			PrimaryColorHex:   doc.Theme.PrimaryColorHex,
			AccentColorHex:    doc.Theme.AccentColorHex,
			FontFamily:        doc.Theme.FontFamily,
			HidePlatformBadge: doc.Theme.HidePlatformBadge,
		},
		Blocks:    blocks,
		Marketing: doc.Marketing,
	}
}

func (l *LocalTenantFS) LoadDoc(_ context.Context, userID, projectID string) (*BlockDocumentV2, error) {
	dir, err := l.tenantDir(userID, projectID)
	if err != nil {
		return nil, err
	}
	mu := l.lockFor(userID, projectID)
	mu.Lock()
	defer mu.Unlock()

	data, err := os.ReadFile(filepath.Join(dir, "blocks.json"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrWorkspaceEmpty
		}
		return nil, err
	}
	var doc BlockDocumentV2
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("corrupt blocks.json: %w", err)
	}
	return &doc, nil
}

func (l *LocalTenantFS) SaveDoc(_ context.Context, userID, projectID string, doc *BlockDocumentV2) error {
	if doc == nil {
		return errors.New("nil document")
	}
	dir, err := l.tenantDir(userID, projectID)
	if err != nil {
		return err
	}
	mu := l.lockFor(userID, projectID)
	mu.Lock()
	defer mu.Unlock()

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	docCopy, err := cloneDoc(doc)
	if err != nil {
		return err
	}
	docCopy.SchemaVersion = 2
	raw, err := json.MarshalIndent(docCopy, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "blocks.json"), raw, 0o644)
}

func (l *LocalTenantFS) PatchBlock(ctx context.Context, userID, projectID, blockID string, props map[string]any, variant string, visible *bool) (*BlockDocumentV2, error) {
	doc, err := l.LoadDoc(ctx, userID, projectID)
	if err != nil {
		return nil, err
	}
	found := false
	for i := range doc.Blocks {
		if doc.Blocks[i].ID == blockID {
			found = true
			if doc.Blocks[i].Props == nil {
				doc.Blocks[i].Props = map[string]any{}
			}
			for k, v := range props {
				doc.Blocks[i].Props[k] = v
			}
			if variant != "" {
				doc.Blocks[i].Variant = variant
			}
			if visible != nil {
				doc.Blocks[i].Visible = *visible
			}
			if (doc.Blocks[i].Type == "navbar" || doc.Blocks[i].Type == "footer") && props["brandName"] != nil {
				if bn, ok := props["brandName"].(string); ok && strings.TrimSpace(bn) != "" {
					doc.Theme.BrandName = strings.TrimSpace(bn)
				}
			}
			break
		}
	}
	if !found {
		return nil, ErrBlockNotFound
	}
	if err := l.SaveDoc(ctx, userID, projectID, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func (l *LocalTenantFS) ReorderBlocks(ctx context.Context, userID, projectID string, orderedIDs []string) (*BlockDocumentV2, error) {
	doc, err := l.LoadDoc(ctx, userID, projectID)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]BlockItem, len(doc.Blocks))
	for _, b := range doc.Blocks {
		byID[b.ID] = b
	}
	next := make([]BlockItem, 0, len(doc.Blocks))
	for _, id := range orderedIDs {
		if b, ok := byID[id]; ok {
			next = append(next, b)
			delete(byID, id)
		}
	}
	for _, b := range doc.Blocks {
		if rem, ok := byID[b.ID]; ok {
			next = append(next, rem)
		}
	}
	doc.Blocks = next
	if err := l.SaveDoc(ctx, userID, projectID, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

func (l *LocalTenantFS) RenderPreview(ctx context.Context, userID, projectID string, opts BuildOptions) (string, error) {
	doc, err := l.LoadDoc(ctx, userID, projectID)
	if err != nil {
		return "", err
	}
	return renderer.RenderBlockDocumentHTML(toRendererDoc(doc), renderer.RenderOptions{
		EditMode:          opts.EditMode,
		LeadEndpoint:      opts.LeadEndpoint,
		PrivacyURL:        opts.PrivacyUrl,
		HidePlatformBadge: opts.HidePlatformBadge,
		CanonicalURL:      opts.CanonicalUrl,
		DisablePixels:     opts.DisablePixels,
	}), nil
}

func (l *LocalTenantFS) BuildStatic(ctx context.Context, userID, projectID string, opts BuildOptions) (string, error) {
	html, err := l.RenderPreview(ctx, userID, projectID, BuildOptions{
		EditMode:          false,
		LeadEndpoint:      opts.LeadEndpoint,
		PrivacyUrl:        opts.PrivacyUrl,
		HidePlatformBadge: opts.HidePlatformBadge,
	})
	if err != nil {
		return "", err
	}
	dir, err := l.tenantDir(userID, projectID)
	if err != nil {
		return "", err
	}
	distDir := filepath.Join(dir, "dist")
	if err := os.MkdirAll(distDir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(distDir, "index.html"), []byte(html), 0o644); err != nil {
		return "", err
	}
	return html, nil
}
