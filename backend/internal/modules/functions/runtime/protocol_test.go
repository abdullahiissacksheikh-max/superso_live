package runtime

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

func TestFrameRoundTrip(t *testing.T) {
	b := []byte(`{"input":{"name":"Ada"},"protocol":"superso.functions/1"}`)
	var buf bytes.Buffer
	if err := WriteFrame(&buf, b); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFrame(&buf)
	if err != nil || !bytes.Equal(got, b) {
		t.Fatal("frame mismatch", err)
	}
}
func TestFrameDenials(t *testing.T) {
	for _, b := range []string{`{"x":"\ud800"}`, `{"x":"\udc00"}`, `{"x":"\ud800\u0041"}`} {
		if ValidateJSON([]byte(b), MaxFrameBytes) == nil {
			t.Fatalf("accepted lone surrogate %s", b)
		}
	}
	for _, b := range []string{`{"x":"\ud83d\ude00"}`, `{"x":"\\ud800"}`} {
		if ValidateJSON([]byte(b), MaxFrameBytes) != nil {
			t.Fatalf("rejected valid unicode %s", b)
		}
	}
	for _, b := range [][]byte{nil, []byte(`{"x":1,"x":2}`), []byte(`{"x":NaN}`), []byte(`{"x":1e999}`), []byte(`{} {}`), {0xff}, bytes.Repeat([]byte("["), 34)} {
		if ValidateJSON(b, MaxFrameBytes) == nil {
			t.Fatalf("accepted invalid JSON %q", b)
		}
	}
	var b bytes.Buffer
	WriteFrame(&b, []byte(`{}`))
	b.WriteByte(0)
	if _, err := ReadFrame(&b); !errors.Is(err, ErrProtocol) {
		t.Fatal("trailing bytes accepted")
	}
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], MaxFrameBytes+1)
	if _, err := ReadFrame(bytes.NewReader(header[:])); err == nil {
		t.Fatal("oversized frame accepted")
	}
	if _, err := ReadFrame(bytes.NewReader([]byte{0, 0, 0, 3, '{', '}'})); err == nil {
		t.Fatal("truncated frame accepted")
	}
}
func TestProfilesRequireExactLocksAndKeys(t *testing.T) {
	for language, p := range Profiles() {
		files := map[string][]byte{"handler" + p.EntryExtension: []byte("fixture"), p.DependencyManifest: []byte("{}"), p.Lockfile: []byte("{}")}
		manifest := []byte(`{"runtime_id":"fixture-v1","entry_point":"handler` + p.EntryExtension + `","dependency_manifest":"` + p.DependencyManifest + `","lockfile":"` + p.Lockfile + `","protocol":"superso.functions/1"}`)
		if _, err := ValidateSource(manifest, files, language, "fixture-v1"); err != nil {
			t.Fatal(language, err)
		}
		if _, err := ValidateSource(manifest, files, language, "other"); err == nil {
			t.Fatal(language, "wrong runtime key accepted")
		}
		delete(files, p.Lockfile)
		if _, err := ValidateSource(manifest, files, language, "fixture-v1"); err == nil {
			t.Fatal(language, "missing lock accepted")
		}
	}
	if (DisabledSupervisor{}).Build() != ErrUnqualified || (DisabledSupervisor{}).Execute() != ErrUnqualified {
		t.Fatal("unqualified host enabled")
	}
}
