package workspace

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func sampleDoc() *BlockDocumentV2 {
	return &BlockDocumentV2{
		SchemaVersion: 2,
		Theme: BlockTheme{
			BrandName:       "Test Spa",
			PrimaryColorHex: "#0f766e",
			AccentColorHex:  "#0d9488",
		},
		Blocks: []BlockItem{
			{
				ID:      "blk_hero",
				Type:    "hero",
				Variant: "split-image",
				Visible: true,
				Props: map[string]any{
					"headline": "Hello World",
				},
			},
			{
				ID:      "blk_footer",
				Type:    "footer",
				Variant: "clean-business",
				Visible: true,
				Props: map[string]any{
					"brandName": "Test Spa",
					"hotline":   "0988123456",
				},
			},
		},
	}
}

func TestLocalTenantFS_IsolationAndPathTraversal(t *testing.T) {
	fs, err := NewLocalTenantFS(t.TempDir())
	if err != nil {
		t.Fatalf("init fs: %v", err)
	}
	ctx := context.Background()

	badIDs := [][2]string{
		{"../etc", "proj_1"},
		{"usr_1", "../../secret"},
		{"usr/1", "proj_1"},
		{"", "proj_1"},
		{"usr_1", "proj.1"},
	}
	for _, pair := range badIDs {
		if err := fs.SaveDoc(ctx, pair[0], pair[1], sampleDoc()); !errors.Is(err, ErrInvalidTenantID) {
			t.Fatalf("expected ErrInvalidTenantID for %v, got %v", pair, err)
		}
		if _, err := fs.LoadDoc(ctx, pair[0], pair[1]); !errors.Is(err, ErrInvalidTenantID) {
			t.Fatalf("expected ErrInvalidTenantID on load for %v, got %v", pair, err)
		}
	}

	if err := fs.SaveDoc(ctx, "usr_a", "proj_1", sampleDoc()); err != nil {
		t.Fatalf("save doc: %v", err)
	}
	if _, err := fs.LoadDoc(ctx, "usr_b", "proj_1"); !errors.Is(err, ErrWorkspaceEmpty) {
		t.Fatalf("expected ErrWorkspaceEmpty for other user, got %v", err)
	}

	doc, err := fs.PatchBlock(ctx, "usr_a", "proj_1", "blk_hero", map[string]any{"headline": "Updated"}, "dark-spotlight", nil)
	if err != nil {
		t.Fatalf("patch block: %v", err)
	}
	if doc.Blocks[0].Props["headline"] != "Updated" || doc.Blocks[0].Variant != "dark-spotlight" {
		t.Fatalf("unexpected patch result: %+v", doc.Blocks[0])
	}

	html, err := fs.BuildStatic(ctx, "usr_a", "proj_1", BuildOptions{LeadEndpoint: "/api/leads"})
	if err != nil || len(html) < 200 {
		t.Fatalf("build static failed: err=%v len=%d", err, len(html))
	}
}

func TestLocalTenantFS_Concurrency(t *testing.T) {
	fs, err := NewLocalTenantFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := fs.SaveDoc(ctx, "usr_race", "proj_race", sampleDoc()); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := fs.PatchBlock(ctx, "usr_race", "proj_race", "blk_hero", map[string]any{"badge": "ok"}, "", nil)
			if err != nil {
				t.Errorf("goroutine %d patch error: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()
}
