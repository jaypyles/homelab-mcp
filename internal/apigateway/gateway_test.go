package apigateway

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jaypyles/homelab-mcp/internal/catalog"
	"github.com/jaypyles/homelab-mcp/internal/inventory"
	"github.com/jaypyles/homelab-mcp/internal/jsonapi"
)

func TestSonarrAPIRequestUsesSecret(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "sonarr-secret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.URL.Path != "/api/v3/system/status" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "sonarr_api"), []byte("sonarr-secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	file, err := inventory.Load(filepath.Join("..", "inventory", "testdata", "media.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	sonarr := file.Services["sonarr"]
	sonarr.URLs.Internal = srv.URL
	file.Services["sonarr"] = sonarr

	cat := catalog.New([]*inventory.File{file}, time.Second, 2)
	gw := New(cat, Secrets{Dir: dir}, 5*time.Second, 12000)

	res := gw.Sonarr(jsonapi.RequestInput{Path: "/api/v3/system/status"})
	if !res.OK || res.Status != http.StatusOK {
		t.Fatalf("unexpected result: %+v", res)
	}
}

func TestProwlarrAPIRequestUsesSecret(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Api-Key") != "prowlarr-secret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.URL.Path != "/api/v1/system/status" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "prowlarr_api"), []byte("prowlarr-secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	file, err := inventory.Load(filepath.Join("..", "inventory", "testdata", "media.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	prowlarr := file.Services["prowlarr"]
	prowlarr.URLs.Internal = srv.URL
	file.Services["prowlarr"] = prowlarr

	cat := catalog.New([]*inventory.File{file}, time.Second, 2)
	gw := New(cat, Secrets{Dir: dir}, 5*time.Second, 12000)

	res := gw.Prowlarr(jsonapi.RequestInput{Path: "/api/v1/system/status"})
	if !res.OK || res.Status != http.StatusOK {
		t.Fatalf("unexpected result: %+v", res)
	}
}