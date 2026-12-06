package cmd

import "testing"

func TestDisableAutoUpdateFlagDefault(t *testing.T) {
	f := RootCmd.PersistentFlags().Lookup("disable-auto-update")
	if f == nil {
		t.Fatal("persistent flag disable-auto-update not registered")
	}
	if f.DefValue != "true" {
		t.Fatalf("disable-auto-update DefValue = %q, want %q", f.DefValue, "true")
	}
	if !flags.DisableAutoUpdate {
		t.Fatalf("flags.DisableAutoUpdate = %v, want true after init()", flags.DisableAutoUpdate)
	}
}
