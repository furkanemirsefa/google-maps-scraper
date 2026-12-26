//nolint:testpackage // tests the unexported visitURL helper directly
package web

import "testing"

func TestVisitURL(t *testing.T) {
	t.Parallel()

	for addr, want := range map[string]string{
		"127.0.0.1:8080": "http://127.0.0.1:8080",
		":8080":          "http://localhost:8080",
		"0.0.0.0:9000":   "http://localhost:9000",
		"[::]:8080":      "http://localhost:8080",
		"[::1]:8080":     "http://[::1]:8080",
	} {
		if got := visitURL(addr); got != want {
			t.Errorf("visitURL(%q) = %q, want %q", addr, got, want)
		}
	}
}
