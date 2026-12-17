package providercheck

import "testing"

func TestLocalOnly(t *testing.T) {
	if !Loopback("http://127.0.0.1:19142") {
		t.Fatal("fixture rejected")
	}
	for _, s := range []string{"", "http://localhost:9000", "https://storage.invalid:443", "http://127.0.0.1:0", "http://127.0.0.1:65536", "http://127.0.0.1:9000/path", "http://127.0.0.1:9000@storage.invalid"} {
		if Loopback(s) {
			t.Fatal("nonfixture endpoint admitted")
		}
	}
}
func TestExplicitRunOnly(t *testing.T) {
	const want = "^TestATVoiceSandboxDial$"
	if !selected(want, "1", want) || ExactRun(false, want) {
		t.Fatal("selector or opt-in")
	}
	for _, r := range []string{"", ".", "TestATVoiceSandboxDial", "^TestAT.*$"} {
		if selected(r, "1", want) {
			t.Fatal("unscoped request")
		}
	}
	for _, n := range []string{"", "0", "2", "-1"} {
		if selected(want, n, want) {
			t.Fatal("unbounded count")
		}
	}
}
