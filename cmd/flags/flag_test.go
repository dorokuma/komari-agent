package flags_pkg

import "testing"

func TestGlobalConfigDefaults(t *testing.T) {
	if !GlobalConfig.DisableAutoUpdate {
		t.Fatalf("GlobalConfig.DisableAutoUpdate = %v, want true", GlobalConfig.DisableAutoUpdate)
	}
}
