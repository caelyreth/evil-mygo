package platform

import "testing"

// TestPluginError checks what a plugin's error says: its code and message,
// or just its message.
func TestPluginError(t *testing.T) {
	if got := (&PluginError{Code: "SQLITE_CANTOPEN", Message: "cannot open"}).Error(); got != "SQLITE_CANTOPEN: cannot open" {
		t.Errorf("Error = %q", got)
	}
	if got := (&PluginError{Message: "cannot open"}).Error(); got != "cannot open" {
		t.Errorf("Error without a code = %q", got)
	}
}
