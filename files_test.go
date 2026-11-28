//go:build !js

package mygo

import (
	"os"
	"path/filepath"
	"testing"
)

// TestBeingReplaced checks how a file of the app is seen while it is
// replaced: the temporary sibling the app leaves next to it says so, and
// no other file does.
func TestBeingReplaced(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if beingReplaced(path) {
		t.Error("a file that is not being replaced is being replaced")
	}

	// The sibling writeAppFile leaves next to the file it replaces.
	sibling := filepath.Join(dir, ".state.json.abcdefgh.tmp")
	if err := os.WriteFile(sibling, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !beingReplaced(path) {
		t.Error("a file with a temporary sibling is not being replaced")
	}
	if err := os.Remove(sibling); err != nil {
		t.Fatal(err)
	}

	// The sibling of another file is not this file's.
	other := filepath.Join(dir, ".other.json.abcdefgh.tmp")
	if err := os.WriteFile(other, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if beingReplaced(path) {
		t.Error("a file with another file's temporary sibling is being replaced")
	}

	// A file that is not there is not being replaced either.
	if beingReplaced(filepath.Join(dir, "missing.json")) {
		t.Error("a file that is not there is being replaced")
	}
}
