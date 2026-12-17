package artifact

import (
	"archive/zip"
	"bytes"
	"os"
	"testing"
)

func TestDriveRoundtripAndTamper(t *testing.T) {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	f, e := w.CreateHeader(&zip.FileHeader{Name: "lib/handler.mjs", Method: zip.Store})
	if e != nil {
		t.Fatal(e)
	}
	f.Write([]byte("fixture"))
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	id := "00000000-0000-4000-8000-000000000001"
	m := Manifest{Protocol: "superso.functions/1", ProjectID: id, FunctionID: id, SourceID: id, BuildID: id, Environment: "development", RuntimeID: "node-fixture", RuntimeImageDigest: Digest(nil), AdapterDigest: Digest(nil), OS: "linux", Arch: "amd64", EntryPoint: "lib/handler.mjs", Files: []FileRecord{{Path: "lib/handler.mjs", SHA256: Digest([]byte("fixture")), SizeBytes: 7}}, SBOMSHA256: Digest(nil), ProvenanceSHA256: Digest(nil)}
	manifest, e := CanonicalManifest(m)
	if e != nil {
		t.Fatal(e)
	}
	file := t.TempDir() + "/drive"
	if os.WriteFile(file, buf.Bytes(), 0600) != nil || SealDrive(file, manifest, Digest(buf.Bytes())) != nil {
		t.Fatal("drive")
	}
	data, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	for _, index := range []int{-1, 0, buf.Len(), len(data) - 512} {
		raw := bytes.Clone(data)
		if index >= 0 {
			raw[index] ^= 1
		}
		dst, e := os.OpenRoot(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		e = UnpackDrive(bytes.NewReader(raw), int64(len(raw)), dst)
		if index < 0 {
			got, err := dst.ReadFile("lib/handler.mjs")
			if e != nil || err != nil || string(got) != "fixture" {
				t.Fatal(e, err)
			}
		} else if e == nil {
			t.Fatal("accepted changed disk", index)
		}
		dst.Close()
	}
}
