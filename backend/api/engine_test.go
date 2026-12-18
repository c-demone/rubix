package api_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/c-demone/rubix/backend/api"
	"github.com/c-demone/rubix/backend/engine"
)

func TestEngineEndpoints(t *testing.T) {
	name := "tofu"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	store, err := engine.Open(filepath.Join(t.TempDir(), "engine.json"))
	if err != nil {
		t.Fatal(err)
	}
	out := "OpenTofu v1.11.2\n"
	store.Run = func(context.Context, string) (string, error) { return out, nil }
	h, err := api.New(api.Config{Token: token, Engine: store})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()

	var st engine.Status
	r, b := do(t, "PUT", ts.URL+"/engine", engine.Config{Engine: engine.OpenTofu, Path: bin}, token)
	if r.StatusCode != 200 || json.Unmarshal(b, &st) != nil || !st.OK || st.Version != "OpenTofu v1.11.2" {
		t.Fatalf("PUT: %d %s", r.StatusCode, b)
	}
	out = "OpenTofu v1.10.0\n"
	r, b = do(t, "GET", ts.URL+"/engine", nil, token)
	if r.StatusCode != 200 || json.Unmarshal(b, &st) != nil || st.OK || st.Message == "" {
		t.Fatalf("GET old: %d %s", r.StatusCode, b)
	}
	if r, _ := do(t, "PUT", ts.URL+"/engine", map[string]string{"engine": "pulumi"}, token); r.StatusCode != 400 {
		t.Fatalf("unknown engine: %d", r.StatusCode)
	}
}
