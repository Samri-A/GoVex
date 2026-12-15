package lsp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncShadowDistinguishesSameBasenameAcrossDirectories(t *testing.T) {
	project := t.TempDir()
	workDir := filepath.Join(project, ".gox")
	stdin, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stdin.Close() })
	c := &goplsClient{
		workDir:  workDir,
		stdin:    stdin,
		shadows:  make(map[string]*trackedShadow),
		uriToGox: make(map[string]string),
	}

	// Leave a legacy shadow in place, as an editor upgrading GoVex would.
	legacy := filepath.Join(workDir, "lsp_shadow", "__route__", "index_shadow.go")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("package routes\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	firstPath := filepath.Join(project, "routes", "admin", "index.gox")
	secondPath := filepath.Join(project, "routes", "blog", "index.gox")
	firstSource, secondSource := pathToFileURI(firstPath), pathToFileURI(secondPath)
	first, _, err := c.SyncShadow(firstPath, firstSource, "mod __route__\nvar adminOnly = 1\n")
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := c.SyncShadow(secondPath, secondSource, "mod __route__\nvar blogOnly = 2\n")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatalf("two source documents share the same shadow URI %q", first)
	}
	firstFile, secondFile := uriToPath(first), uriToPath(second)
	if filepath.Dir(firstFile) != filepath.Dir(secondFile) {
		t.Fatal("the two shadows no longer share one Go package directory")
	}
	if filepath.Dir(firstFile) == filepath.Dir(legacy) {
		t.Fatal("new shadows share a package with stale pre-upgrade files")
	}
	for _, f := range []struct{ path, symbol string }{{firstFile, "adminOnly"}, {secondFile, "blogOnly"}} {
		data, err := os.ReadFile(f.path)
		if err != nil || !strings.Contains(string(data), "package routes\nvar "+f.symbol) {
			t.Errorf("%s did not preserve its package and source: %q (%v)", f.path, data, err)
		}
	}
	locations := c.remapLocations([]map[string]any{{"uri": first}, {"uri": second}})
	if locations[0]["uri"] != firstSource || locations[1]["uri"] != secondSource {
		t.Fatalf("remapped locations = %v; want %q and %q", locations, firstSource, secondSource)
	}
	updated, _, err := c.SyncShadow(firstPath, firstSource, "mod __route__\nvar adminOnly = 3\n")
	if err != nil || updated != first {
		t.Fatalf("editing a file changed its shadow URI to %q (%v), want %q", updated, err, first)
	}
}
