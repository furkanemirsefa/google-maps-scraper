//nolint:testpackage // tests the unexported defaultWebAddr helper directly
package runner

import "testing"

func TestDefaultWebAddrIsLoopback(t *testing.T) {
	t.Setenv(webAddrEnv, "")

	if got := defaultWebAddr(); got != "127.0.0.1:8080" {
		t.Fatalf("defaultWebAddr() = %q, want 127.0.0.1:8080", got)
	}
}

func TestDefaultWebAddrUsesExplicitEnv(t *testing.T) {
	t.Setenv(webAddrEnv, ":8080")

	if got := defaultWebAddr(); got != ":8080" {
		t.Fatalf("defaultWebAddr() = %q, want :8080", got)
	}
}
