package demo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaterialize(t *testing.T) {
	dir := t.TempDir()
	project, cfg, err := Materialize(dir)
	if err != nil {
		t.Fatal(err)
	}
	if project != dir {
		t.Fatalf("project=%q want %q", project, dir)
	}
	for _, name := range []string{"payments.js", "app.log", "faultline.yaml", "COMPOSE.md", "AGENT.md"} {
		if _, err := os.Stat(filepath.Join(project, name)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	raw, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "sources:") {
		t.Fatalf("config missing sources: %s", raw)
	}
	logBody, err := os.ReadFile(filepath.Join(project, "app.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(logBody), "payments.js") {
		t.Fatalf("log should reference payments.js: %s", logBody)
	}
}
