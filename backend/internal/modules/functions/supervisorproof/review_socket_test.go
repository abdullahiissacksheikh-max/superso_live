package supervisorproof

import "testing"

func TestReviewSocketDefaultsAndValidation(t *testing.T) {
	// The default must stay byte-for-byte the previous staging constant.
	if ReviewSocket != "/run/superso-artifact-review/request.sock" || ReviewRuntimeRoot != "/run/superso-artifact-review" || ReviewSocketPath(ReviewRuntimeRoot) != ReviewSocket {
		t.Fatal("staging default changed")
	}
	for root, want := range map[string]bool{
		"/run/superso-artifact-review":              true,
		"/run/superso-artifact-review-production":   true,
		"/run/superso-artifact-review-staging":      true,
		"/run/superso-artifact-review-development":  true,
		"run/superso-artifact-review-production":    false,
		"/run/superso-artifact-review-production/":  false,
		"/run/superso-artifact-review/../etc":       false,
		"/run/../run/superso-artifact-review":       false,
		"/run/superso-artifact-review-prod":         false,
		"/run/superso-artifact-review-Production":   false,
		"/var/run/superso-artifact-review":          false,
		"/run/superso-artifact-reviewx":             false,
		"/run/superso-artifact-review-production/x": false,
		"": false,
	} {
		if ValidReviewRoot(root) != want {
			t.Fatalf("root %q: want %v", root, want)
		}
	}
	if ReviewRootStage("/run/superso-artifact-review-production") != "production" || ReviewRootStage(ReviewRuntimeRoot) != "" {
		t.Fatal("root stage")
	}
	if !ReviewRootScope(ReviewRuntimeRoot, "staging") || ReviewRootScope(ReviewRuntimeRoot, "production") || ReviewRootScope("/run/superso-artifact-review-production", "staging") || !ReviewRootScope("/run/superso-artifact-review-production", "production") || ReviewRootScope("/tmp/x", "staging") {
		t.Fatal("root scope")
	}
	for _, c := range []struct {
		path, stage string
		want        bool
	}{
		{"", "staging", true},
		{"", "production", false},
		{"", "development", false},
		{ReviewSocket, "staging", true},
		{ReviewSocket, "production", false},
		{"/run/superso-artifact-review-staging/request.sock", "staging", true},
		{"/run/superso-artifact-review-production/request.sock", "production", true},
		{"/run/superso-artifact-review-production/request.sock", "staging", false},
		{"/run/superso-artifact-review-production/request.sockx", "production", false},
		{"/run/superso-artifact-review-production//request.sock", "production", false},
		{"/run/superso-artifact-review-production/../superso-artifact-review/request.sock", "production", false},
		{"relative/request.sock", "production", false},
	} {
		if ReviewScope(c.path, c.stage) != c.want {
			t.Fatalf("scope %q %s: want %v", c.path, c.stage, c.want)
		}
	}
}
