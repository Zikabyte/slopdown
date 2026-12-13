package cmd

import "testing"

func TestBuildVersion(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	version = "1.2.3"
	if got := buildVersion(); got != "1.2.3" {
		t.Errorf("with a release version, got %q, want 1.2.3", got)
	}
	version = ""
	// A test binary has no module version, so it counts as a checkout build.
	if got := buildVersion(); got != "dev" {
		t.Errorf("without a version, got %q, want dev", got)
	}
}
