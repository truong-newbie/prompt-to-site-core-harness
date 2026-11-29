package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prompttosite/harness/internal/storage"
	"github.com/prompttosite/harness/internal/workspace"
)

type mockVerifier struct{}

func (m mockVerifier) VerifyToken(_ context.Context, tok string) (string, string, bool) {
	if tok == "p2s_valid_token" {
		return "usr_test", "proj_test", true
	}
	return "", "", false
}

func TestMCPAuthAndTools(t *testing.T) {
	tmp := t.TempDir()
	driver, err := workspace.NewLocalTenantFS(tmp)
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewLocalStorage(tmp+"/pub", "http://localhost:8080/static")
	if err != nil {
		t.Fatal(err)
	}

	err = driver.SaveDoc(context.Background(), "usr_test", "proj_test", &workspace.BlockDocumentV2{
		SchemaVersion: 2,
		Theme:         workspace.BlockTheme{BrandName: "Spa A", PrimaryColorHex: "#1d4ed8", AccentColorHex: "#0284c7"},
		Blocks: []workspace.BlockItem{
			{ID: "blk_hero", Type: "hero", Variant: "split-image", Visible: true, Props: map[string]any{"headline": "Old"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	srv := NewServer(driver, store, mockVerifier{}, "", "")

	// 1. No token -> 401
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	rr := httptest.NewRecorder()
	srv.HandleHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rr.Code)
	}

	// 2. Valid token patch_block
	patchBody := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"patch_block","arguments":{"blockId":"blk_hero","props":{"headline":"New Headline"}}}}`
	req2 := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(patchBody))
	req2.Header.Set("Authorization", "Bearer p2s_valid_token")
	rr2 := httptest.NewRecorder()
	srv.HandleHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200 on patch_block, got %d: %s", rr2.Code, rr2.Body.String())
	}

	loaded, err := driver.LoadDoc(context.Background(), "usr_test", "proj_test")
	if err != nil || loaded.Blocks[0].Props["headline"] != "New Headline" {
		t.Fatalf("patch did not persist: err=%v doc=%+v", err, loaded)
	}

	// 3. deploy_site
	depBody := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"deploy_site","arguments":{}}}`
	req3 := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(depBody))
	req3.Header.Set("Authorization", "Bearer p2s_valid_token")
	rr3 := httptest.NewRecorder()
	srv.HandleHTTP(rr3, req3)
	if rr3.Code != http.StatusOK {
		t.Fatalf("expected 200 on deploy_site, got %d", rr3.Code)
	}
	var rpcResp map[string]any
	_ = json.Unmarshal(rr3.Body.Bytes(), &rpcResp)
	if rpcResp["error"] != nil {
		t.Fatalf("unexpected rpc error: %v", rpcResp["error"])
	}
}
