package credfile

import (
	"io/fs"
	"os"
	"syscall"
	"testing"
	"time"
)

type fakeInfo struct {
	mode     fs.FileMode
	uid, gid uint32
}

func (f fakeInfo) Name() string       { return "x" }
func (f fakeInfo) Size() int64        { return 1 }
func (f fakeInfo) Mode() fs.FileMode  { return f.mode }
func (f fakeInfo) ModTime() time.Time { return time.Time{} }
func (f fakeInfo) IsDir() bool        { return false }
func (f fakeInfo) Sys() any           { return &syscall.Stat_t{Uid: f.uid, Gid: f.gid} }

func TestCredentialModes(t *testing.T) {
	unit := "/run/credentials/superso-artifact-scan.service/scanner.seed"
	for _, c := range []struct {
		name string
		path string
		fi   os.FileInfo
		want bool
	}{
		{"0400 anywhere", "/etc/x/seed", fakeInfo{mode: 0o400}, true},
		{"0440 root:root in unit dir", unit, fakeInfo{mode: 0o440}, linuxOnly},
		{"0440 non-root owner", unit, fakeInfo{mode: 0o440, uid: 1000}, false},
		{"0440 non-root group", unit, fakeInfo{mode: 0o440, gid: 5}, false},
		{"0440 outside credentials", "/etc/superso/scanner.seed", fakeInfo{mode: 0o440}, false},
		{"0440 nested below unit dir", "/run/credentials/superso-artifact-scan.service/sub/scanner.seed", fakeInfo{mode: 0o440}, false},
		{"0440 other unit family", "/run/credentials/other.service/scanner.seed", fakeInfo{mode: 0o440}, false},
		{"0440 stage-scoped unit dir", "/run/credentials/superso-artifact-scan-production.service/scanner.seed", fakeInfo{mode: 0o440}, linuxOnly},
		{"0440 unknown stage suffix", "/run/credentials/superso-artifact-scan-prod.service/scanner.seed", fakeInfo{mode: 0o440}, false},
		{"0440 unclean path", "/run/credentials/superso-artifact-scan.service/../superso-artifact-scan.service/scanner.seed", fakeInfo{mode: 0o440}, false},
		{"0444", unit, fakeInfo{mode: 0o444}, false},
		{"0460", unit, fakeInfo{mode: 0o460}, false},
		{"0600", unit, fakeInfo{mode: 0o600}, false},
		{"symlink", unit, fakeInfo{mode: fs.ModeSymlink | 0o400}, false},
	} {
		if got := Acceptable(c.path, c.fi); got != c.want {
			t.Fatalf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestUnit(t *testing.T) {
	for _, c := range []struct {
		dir, role, stage string
		ok               bool
	}{
		{"/run/credentials/superso-artifact-scan.service", "scan", "", true},
		{"/run/credentials/superso-artifact-intake.service", "intake", "", true},
		{"/run/credentials/superso-artifact-intake-production.service", "intake", "production", true},
		{"/run/credentials/superso-artifact-verify-staging.service", "verify", "staging", true},
		{"/run/credentials/superso-artifact-verify-development.service", "verify", "development", true},
		{"/run/credentials/superso-artifact-verify-prod.service", "", "", false},
		{"/run/credentials/superso-artifact-verify.service/", "", "", false},
		{"/run/credentials/../credentials/superso-artifact-verify.service", "", "", false},
		{"run/credentials/superso-artifact-verify.service", "", "", false},
		{"/tmp/credentials/superso-artifact-verify.service", "", "", false},
		{"/run/credentials/other-verify.service", "", "", false},
		{"/run/credentials/superso-artifact-verify-production-x.service", "", "", false},
		{"", "", "", false},
	} {
		role, stage, ok := Unit(c.dir)
		if role != c.role || stage != c.stage || ok != c.ok {
			t.Fatalf("%q: got %q %q %v", c.dir, role, stage, ok)
		}
	}
}
