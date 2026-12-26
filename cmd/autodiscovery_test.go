package cmd

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSaveAutoDiscoveryConfigUsesMode0600AndTightensExistingFile(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "auto-discovery.json")

	// Pre-create with overly permissive 0644 to verify explicit Chmod tightens it.
	if err := os.WriteFile(cfgPath, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := saveAutoDiscoveryConfigToPath(cfgPath, &AutoDiscoveryConfig{
		UUID:  "11111111-1111-4111-8111-111111111111",
		Token: "test-placeholder-token",
	}); err != nil {
		t.Fatalf("saveAutoDiscoveryConfigToPath: %v", err)
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("existing file mode = %04o, want 0600", info.Mode().Perm())
		}
	}

	// Fresh file creation also gets 0600.
	freshPath := filepath.Join(dir, "fresh-auto-discovery.json")
	if err := saveAutoDiscoveryConfigToPath(freshPath, &AutoDiscoveryConfig{
		UUID:  "22222222-2222-4222-8222-222222222222",
		Token: "test-placeholder-token-2",
	}); err != nil {
		t.Fatalf("saveAutoDiscoveryConfigToPath fresh: %v", err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(freshPath)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("fresh file mode = %04o, want 0600", info.Mode().Perm())
		}
	}
}
