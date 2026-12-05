package view

import (
	"io/fs"
	"strings"
	"testing"
)

// TestAssetsServesBuiltTrace serves the browser library from dist.
func TestAssetsServesBuiltTrace(t *testing.T) {
	body, err := fs.ReadFile(Assets(), "assets/oida-trace.js")
	if err != nil {
		t.Fatalf("read trace: %v", err)
	}
	if !strings.Contains(string(body), "oidaTrace") {
		t.Fatalf("the served trace is not the built library: %s", string(body[:80]))
	}
	if _, err := fs.Stat(Assets(), "assets/oida.js"); err != nil {
		t.Fatalf("stat live script: %v", err)
	}
}
