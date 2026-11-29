package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/prompttosite/harness/internal/httpapi"
	"github.com/prompttosite/harness/internal/mcp"
	"github.com/prompttosite/harness/internal/storage"
	"github.com/prompttosite/harness/internal/workspace"
)

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := env("PORT", "8080")
	appEnv := strings.ToLower(env("ENV", "development"))
	stateless := strings.EqualFold(env("STATELESS_MODE", "false"), "true")
	dataRoot := env("DATA_ROOT", "./harness_data")
	hmacSecret := env("HARNESS_HMAC_SECRET", "")

	if appEnv == "production" && len(hmacSecret) < httpapi.MinHMACSecretLen {
		log.Fatalf("HARNESS_HMAC_SECRET must be at least %d characters in production", httpapi.MinHMACSecretLen)
	}

	var driver workspace.WorkspaceDriver
	var assetStore storage.AssetStorage

	if !stateless {
		fsDriver, err := workspace.NewLocalTenantFS(dataRoot)
		if err != nil {
			log.Fatalf("init workspace driver: %v", err)
		}
		driver = fsDriver
	} else {
		log.Println("Workspace: STATELESS_MODE=true (local disk disabled)")
	}

	r2Endpoint := env("R2_ENDPOINT", "")
	r2Bucket := env("R2_BUCKET", "")
	r2Access := env("R2_ACCESS_KEY_ID", "")
	r2Secret := env("R2_SECRET_ACCESS_KEY", "")
	r2Public := env("R2_PUBLIC_URL", "")

	if r2Endpoint != "" && r2Bucket != "" && r2Access != "" && r2Secret != "" {
		assetStore = storage.NewR2Storage(r2Endpoint, r2Bucket, r2Access, r2Secret, r2Public)
		log.Println("Storage: Cloudflare R2 enabled")
	} else if !stateless {
		pubDir := filepath.Join(dataRoot, "published")
		ls, err := storage.NewLocalStorage(pubDir, "")
		if err != nil {
			log.Fatalf("init local storage: %v", err)
		}
		assetStore = ls
		log.Printf("Storage: Local fallback at %s", pubDir)
	} else {
		log.Println("Storage: Stateless mode (in-memory/HTML response only)")
	}

	mux := http.NewServeMux()
	apiSrv := &httpapi.Server{
		Driver:     driver,
		Storage:    assetStore,
		HMACSecret: hmacSecret,
	}
	apiSrv.RegisterRoutes(mux)

	if !stateless && driver != nil {
		studioURL := env("STUDIO_INTERNAL_URL", "")
		verifier := mcp.NewStudioTokenVerifier(studioURL, hmacSecret)
		mcpSrv := mcp.NewServer(driver, assetStore, verifier, studioURL, hmacSecret)
		mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
			if _, ok := httpapi.VerifyServiceRequest(r, nil, hmacSecret); !ok {
				httpapi.ServiceAuthError(w)
				return
			}
			mcpSrv.HandleHTTP(w, r)
		})
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("PromptToSite Go Native Harness listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
