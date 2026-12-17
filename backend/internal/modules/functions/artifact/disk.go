package artifact

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

// SealDrive appends the already verified manifest and a sector-aligned footer.
// The host does not open the ZIP or execute any image content.
func SealDrive(file string, manifest []byte, digest string) error {
	if _, e := ParseManifest(manifest); e != nil || !validDigest(digest) {
		return ErrIntegrity
	}
	f, e := os.OpenFile(file, os.O_WRONLY|os.O_APPEND, 0)
	if e != nil {
		return e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Size() < 1 || st.Size() > MaxArtifactBytes {
		return ErrIntegrity
	}
	footer := make([]byte, 512)
	copy(footer, "SFNGUEST")
	binary.BigEndian.PutUint64(footer[8:], uint64(st.Size()))
	binary.BigEndian.PutUint64(footer[16:], uint64(len(manifest)))
	copy(footer[24:], digest)
	copy(footer[88:], Digest(manifest))
	pad := (512 - (st.Size()+int64(len(manifest)))%512) % 512
	for _, part := range [][]byte{manifest, make([]byte, pad), footer} {
		if _, e = f.Write(part); e != nil {
			return e
		}
	}
	return f.Sync()
}

// UnpackDrive runs inside a fresh guest, before privilege drop and before the
// app tmpfs is remounted read-only. Any partial write aborts boot.
func UnpackDrive(src io.ReaderAt, size int64, dst *os.Root) error {
	if size < 1024 || size%512 != 0 || size > MaxArtifactBytes+MaxManifestBytes+1024 {
		return ErrIntegrity
	}
	footer := make([]byte, 512)
	if _, err := src.ReadAt(footer, size-512); err != nil || string(footer[:8]) != "SFNGUEST" {
		return ErrIntegrity
	}
	zlen, mlen := binary.BigEndian.Uint64(footer[8:]), binary.BigEndian.Uint64(footer[16:])
	if zlen < 1 || zlen > MaxArtifactBytes || mlen < 1 || mlen > MaxManifestBytes || int64((zlen+mlen+511)/512+1)*512 != size {
		return ErrIntegrity
	}
	manifest := make([]byte, mlen)
	if _, err := src.ReadAt(manifest, int64(zlen)); err != nil || Digest(manifest) != string(footer[88:152]) {
		return ErrIntegrity
	}
	m, err := ParseManifest(manifest)
	if err != nil {
		return err
	}
	h := sha256.New()
	if _, err = io.Copy(h, io.NewSectionReader(src, 0, int64(zlen))); err != nil || hex.EncodeToString(h.Sum(nil)) != string(footer[24:88]) {
		return ErrIntegrity
	}
	z, err := zip.NewReader(src, int64(zlen))
	if err != nil || len(z.File) != len(m.Files) {
		return ErrIntegrity
	}
	entryManifest, _ := json.Marshal(map[string]string{"entry_point": m.EntryPoint})
	hasEntry := false
	for i, entry := range z.File {
		want := m.Files[i]
		if entry.Name != want.Path || !entry.Mode().IsRegular() || entry.Method != zip.Store || entry.Flags&1 != 0 || entry.UncompressedSize64 != uint64(want.SizeBytes) || entry.CompressedSize64 != entry.UncompressedSize64 {
			return ErrIntegrity
		}
		if entry.Name == "manifest.json" {
			if want.SHA256 != Digest(entryManifest) || want.SizeBytes != int64(len(entryManifest)) {
				return ErrIntegrity
			}
			hasEntry = true
		}
		input, e := entry.Open()
		if e != nil {
			return ErrIntegrity
		}
		mode := os.FileMode(0444)
		if entry.Name == "runner" && m.EntryPoint == entry.Name {
			mode = 0555
		}
		e = putFile(dst, want, input, mode)
		input.Close()
		if e != nil {
			return e
		}
	}
	if hasEntry {
		return nil
	}
	return putFile(dst, FileRecord{Path: "manifest.json", SHA256: Digest(entryManifest), SizeBytes: int64(len(entryManifest))}, bytes.NewReader(entryManifest), 0444)
}
func putFile(dst *os.Root, want FileRecord, r io.Reader, mode os.FileMode) error {
	if !SafePath(want.Path) || dst.MkdirAll(filepath.Dir(want.Path), 0755) != nil {
		return ErrIntegrity
	}
	f, e := dst.OpenFile(want.Path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if e != nil {
		return ErrIntegrity
	}
	h := sha256.New()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, want.SizeBytes+1))
	if f.Close() != nil || e != nil || n != want.SizeBytes || hex.EncodeToString(h.Sum(nil)) != want.SHA256 {
		return ErrIntegrity
	}
	return nil
}
