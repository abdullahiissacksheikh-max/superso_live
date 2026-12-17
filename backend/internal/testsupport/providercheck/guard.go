// Package providercheck confines provider integration tests to explicit runs.
// No flag, credential or ambient environment alone is an authorization.
package providercheck

import (
	"flag"
	"strconv"
	"strings"
	"testing"
)

func ExactRun(approved bool, selector string) bool {
	run, count := flag.Lookup("test.run"), flag.Lookup("test.count")
	explicit := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "test.count" {
			explicit = true
		}
	})
	return approved && explicit && run != nil && count != nil && selected(run.Value.String(), count.Value.String(), selector)
}
func selected(run, count, selector string) bool {
	return selector != "" && run == selector && count == "1"
}

// Disposable S3 credentials must never be sent to a nonlocal endpoint.
func Loopback(endpoint string) bool {
	port, ok := strings.CutPrefix(endpoint, "http://127.0.0.1:")
	n, err := strconv.Atoi(port)
	return ok && err == nil && n > 0 && n <= 65535 && strconv.Itoa(n) == port
}
func RequireLoopback(t *testing.T, endpoint string) {
	t.Helper()
	if !Loopback(endpoint) {
		t.Fatal("only a disposable IPv4 loopback S3 endpoint is allowed")
	}
}
