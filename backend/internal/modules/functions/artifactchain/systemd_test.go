package artifactchain

import (
	"strings"
	"testing"
	"time"
)

func TestSystemdRunnerArgsAreExactAndConfined(t *testing.T) {
	s := SystemdRunner{Users: map[string]string{"workload": "sfn-art-workload", "scan": "sfn-art-scan", "verify": "sfn-art-verify", "manifest": "sfn-art-manifest", "observe": "sfn-art-observe"},
		ReviewBin: "/usr/libexec/superso/functions-artifact-review", ScanBin: "/usr/libexec/superso/functions-artifact-scan", ClamdDir: "/run/clamav"}
	for _, r := range Roles {
		creds := map[string]string{}
		for _, n := range append(append([]string{}, r.Inputs...), r.Static...) {
			creds[n] = "/x/" + n
		}
		a, e := s.Args(r, creds, 17*time.Second)
		if e != nil {
			t.Fatal(e)
		}
		j := strings.Join(a, " ")
		for _, want := range []string{"--unit=" + r.Unit, "User=" + s.Users[r.Name], "PrivateNetwork=yes", "RestrictAddressFamilies=AF_UNIX",
			"NoNewPrivileges=yes", "CapabilityBoundingSet= ", "MemorySwapMax=0", "LimitCORE=0", "RuntimeMaxSec=17", "StandardError=null"} {
			if !strings.Contains(j+" ", want) {
				t.Fatalf("%s: missing %q in %s", r.Name, want, j)
			}
		}
		for n := range creds {
			if !strings.Contains(j, "LoadCredential="+n+":/x/"+n) {
				t.Fatalf("%s: credential %s not passed", r.Name, n)
			}
		}
		if (r.Name == "scan") != strings.Contains(j, "BindReadOnlyPaths=/run/clamav") {
			t.Fatalf("%s: clamd socket access must be scan-only", r.Name)
		}
		if bin := a[len(a)-1]; (r.Name == "scan") != (bin == s.ScanBin) {
			t.Fatalf("%s: wrong binary %s", r.Name, bin)
		}
	}
	if _, e := s.Args(Roles[0], nil, 500*time.Millisecond); e == nil {
		t.Fatal("no time left must refuse")
	}
	bad := s
	bad.Users = map[string]string{"workload": "root;x"}
	if _, e := bad.Args(Roles[0], nil, 10*time.Second); e == nil {
		t.Fatal("unsafe user accepted")
	}
}
