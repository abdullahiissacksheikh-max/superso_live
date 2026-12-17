package artifact

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
)

const MaxArtifactBytes = 100 << 20
const MaxManifestBytes = 1 << 20

var ErrIntegrity = errors.New("artifact integrity verification failed")

func Digest(b []byte) string { d := sha256.Sum256(b); return hex.EncodeToString(d[:]) }
func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}

// Store is a development-only private local object store. It provides immutable
// no-overwrite objects; durability, encryption and key custody are separate gates.
// Its parent must be private to the trusted artifact process, never guest mounted.
type Store struct{ root *os.Root }

func OpenStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("artifact directory must be private")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}
func (s *Store) Close() error { return s.root.Close() }

// Put bounds a stream in quarantine, verifies the caller's digest, fsyncs it,
// then publishes through a hard link so concurrent puts cannot overwrite bytes.
func (s *Store) Put(r io.Reader, expected string) (err error) {
	if !validDigest(expected) {
		return ErrIntegrity
	}
	// Random temporary names, rather than a digest-selected shared staging file.
	var nonce [32]byte
	// Generate names without exposing payload bytes through the temporary path.
	if _, err = rand.Read(nonce[:]); err != nil {
		return err
	}
	temp := ".quarantine-" + hex.EncodeToString(nonce[:])
	f, err := s.root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer s.root.Remove(temp)
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, MaxArtifactBytes+1))
	if copyErr != nil || n > MaxArtifactBytes || hex.EncodeToString(h.Sum(nil)) != expected {
		f.Close()
		return ErrIntegrity
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = s.root.Link(temp, expected); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		_, err = s.Get(expected)
		return err
	}
	d, err := s.root.Open(".")
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

// Get always rechecks digest before returning payload. Corruption fails closed.
func (s *Store) Get(digest string) ([]byte, error) {
	if !validDigest(digest) {
		return nil, ErrIntegrity
	}
	info, err := s.root.Lstat(digest)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxArtifactBytes {
		return nil, ErrIntegrity
	}
	f, err := s.root.Open(digest)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, MaxArtifactBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > MaxArtifactBytes || Digest(b) != digest {
		return nil, ErrIntegrity
	}
	return b, nil
}

// Sign binds the exact validated manifest bytes, object digest and signing key ID.
// Keys are supplied by a trusted gateway; builders must never receive this key.
func Sign(manifest []byte, objectDigest, keyID string, key ed25519.PrivateKey) ([]byte, error) {
	if len(key) != ed25519.PrivateKeySize || len(manifest) == 0 || len(manifest) > MaxManifestBytes || !validDigest(objectDigest) || keyID == "" {
		return nil, ErrIntegrity
	}
	return ed25519.Sign(key, signingBytes(manifest, objectDigest, keyID)), nil
}
func Verify(manifest []byte, objectDigest, keyID string, signature []byte, key ed25519.PublicKey) error {
	if len(key) != ed25519.PublicKeySize || len(manifest) == 0 || len(manifest) > MaxManifestBytes || !validDigest(objectDigest) || keyID == "" || !ed25519.Verify(key, signingBytes(manifest, objectDigest, keyID), signature) {
		return ErrIntegrity
	}
	return nil
}
func signingBytes(manifest []byte, digest, keyID string) []byte {
	// Length-prefix all variable fields; no delimiter ambiguity across identities.
	var b bytes.Buffer
	b.WriteString("superso.functions.artifact/1\x00")
	for _, v := range [][]byte{[]byte(keyID), []byte(digest), manifest} {
		n := uint64(len(v))
		for i := 7; i >= 0; i-- {
			// #nosec G115 -- big-endian length encoding; truncation per byte is intended
			b.WriteByte(byte(n >> uint(i*8)))
		}
		b.Write(v)
	}
	return b.Bytes()
}
