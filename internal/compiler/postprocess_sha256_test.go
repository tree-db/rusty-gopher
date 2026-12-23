package compiler

import "testing"

func TestSHA256OfflineDependencyFailureKeepsToolErrorsSeparate(t *testing.T) {
	for _, tt := range []struct {
		detail string
		want   bool
	}{
		{"error: no matching package named sha2 found\nusing offline mode (--offline)", true},
		{"failed to download cfg-if; attempting to make an HTTP request, but --offline was specified", true},
		{"Rust lint failed while using offline mode", false},
		{"no matching package named sha2 found", false},
		{"the lock file needs to be updated but --locked was passed", false},
	} {
		if got := sha256OfflineDependencyFailure(tt.detail); got != tt.want {
			t.Errorf("dependency diagnostic %q = %t, want %t", tt.detail, got, tt.want)
		}
	}
}
