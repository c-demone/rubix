package api_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/c-demone/rubix/backend/templates"
)

func TestConnectivity(t *testing.T) {
	ts, _ := server(t)
	tp, _ := templates.Get("hpc-cluster")
	ask := func(src, dst string, port int) (int, map[string]any) {
		r, b := do(t, "POST", ts.URL+"/connectivity", map[string]any{"diagram": tp.Diagram, "source": src, "target": dst, "port": port}, token)
		var out map[string]any
		_ = json.Unmarshal(b, &out)
		return r.StatusCode, out
	}
	code, out := ask("vm-c1", "vm-login", 22)
	if code != 200 || out["allowed"] != true || !strings.Contains(out["rule"].(string), "nsg-mgmt rule ssh") {
		t.Fatalf("vm-c1 → vm-login:22 = %d %v", code, out)
	}
	if p := out["path"].([]any); len(p) < 2 || p[0].(map[string]any)["id"] != "vm-c1" {
		t.Fatalf("path: %v", p)
	}
	if _, out = ask("internet", "vm-login", 22); out["allowed"] != false || !strings.Contains(out["reason"].(string), "no public IP") {
		t.Fatalf("internet → vm-login: %v", out)
	}
	if code, _ = ask("vm-c1", "", 22); code != 400 {
		t.Fatalf("no target: %d", code)
	}
	if code, _ = ask("vm-c1", "vm-login", 70000); code != 400 {
		t.Fatalf("bad port: %d", code)
	}
}
