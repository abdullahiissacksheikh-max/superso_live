package gateway

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"sync"
	"time"
)

var magic = []byte("SFNENC02")

func all(w io.Writer, b []byte) error {
	n, e := w.Write(b)
	if e != nil {
		return e
	}
	if n != len(b) {
		return io.ErrShortWrite
	}
	return nil
}
func nonce(prefix []byte, index uint32) []byte {
	n := make([]byte, 12)
	copy(n, prefix)
	binary.BigEndian.PutUint32(n[8:], index)
	return n
}
func recordAAD(header []byte, index, size uint32) []byte {
	a := append([]byte("superso.functions.object-record/1\x00"), header...)
	var b [8]byte
	binary.BigEndian.PutUint32(b[:4], index)
	binary.BigEndian.PutUint32(b[4:], size)
	return append(a, b[:]...)
}
func encode(ctx context.Context, f *os.File, spec ObjectSpec, vault Vault, input io.Reader) error {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return err
	}
	defer clear(key)
	wrapped, err := vault.Wrap(ctx, spec, key)
	if err != nil {
		return err
	}
	if len(wrapped.KeyID) < 1 || len(wrapped.KeyID) > 128 || len(wrapped.Nonce) != 12 || len(wrapped.Ciphertext) != 48 {
		return ErrIntegrity
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	g, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	h := manifest{Version: 2, Object: spec, Wrapped: wrapped, NoncePrefix: make([]byte, 8), CreatedAt: time.Now().UTC()}
	if _, err = rand.Read(h.NoncePrefix); err != nil {
		return err
	}
	metadata, err := json.Marshal(h)
	if err != nil {
		return err
	}
	defer clear(metadata)
	protected, err := vault.SealMetadata(ctx, "object/"+identity(spec), metadata)
	if err != nil {
		return err
	}
	if len(protected.KeyID) < 1 || len(protected.KeyID) > 128 || len(protected.Nonce) != 12 || len(protected.Ciphertext) < 4112 || len(protected.Ciphertext) > 8208 {
		return ErrIntegrity
	}
	header, err := json.Marshal(protectedHeader{Binding: identity(spec), Metadata: protected})
	if err != nil || len(header) > 8192 {
		return ErrIntegrity
	}
	if err = all(f, magic); err != nil {
		return err
	}
	var b [4]byte
	// #nosec G115 -- header length is bounded to 8192 above
	binary.BigEndian.PutUint32(b[:], uint32(len(header)))
	if err = all(f, b[:]); err != nil {
		return err
	}
	if err = all(f, header); err != nil {
		return err
	}
	hash := sha256.New()
	buf := make([]byte, chunkBytes)
	defer clear(buf)
	var total int64
	var index uint32
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n, readErr := io.ReadFull(input, buf)
		if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
			return readErr
		}
		if int64(n) > spec.SizeBytes-total {
			return ErrIntegrity
		}
		total += int64(n)
		hash.Write(buf[:n])
		if n > 0 {
			clear(buf[n:])
			binary.BigEndian.PutUint32(b[:], uint32(chunkBytes))
			if err = all(f, b[:]); err != nil {
				return err
			}
			if err = all(f, g.Seal(nil, nonce(h.NoncePrefix, index), buf, recordAAD(header, index, uint32(chunkBytes)))); err != nil {
				return err
			}
			index++
		}
		if readErr != nil {
			break
		}
	}
	if total != spec.SizeBytes || hex.EncodeToString(hash.Sum(nil)) != spec.SHA256 {
		return ErrIntegrity
	}
	// Final authenticated empty record distinguishes complete streams from valid
	// encrypted prefixes; every zero-byte object still authenticates its header.
	binary.BigEndian.PutUint32(b[:], 0)
	if err = all(f, b[:]); err != nil {
		return err
	}
	return all(f, g.Seal(nil, nonce(h.NoncePrefix, index), nil, recordAAD(header, index, 0)))
}
func readProtectedHeader(ctx context.Context, f *os.File, vault Vault) (manifest, []byte, error) {
	var h manifest
	var pre [12]byte
	if _, e := io.ReadFull(f, pre[:]); e != nil || !bytes.Equal(pre[:8], magic) {
		return h, nil, ErrIntegrity
	}
	size := binary.BigEndian.Uint32(pre[8:])
	if size < 2 || size > 8192 {
		return h, nil, ErrIntegrity
	}
	outer := make([]byte, size)
	if _, e := io.ReadFull(f, outer); e != nil {
		return h, nil, ErrIntegrity
	}
	var protected protectedHeader
	if fnruntime.ValidateJSON(outer, 8192) != nil {
		return h, nil, ErrIntegrity
	}
	decoder := json.NewDecoder(bytes.NewReader(outer))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&protected) != nil {
		return h, nil, ErrIntegrity
	}
	canonical, _ := json.Marshal(protected)
	if !bytes.Equal(canonical, outer) || !validDigest(protected.Binding) {
		return h, nil, ErrIntegrity
	}
	plain, e := vault.OpenMetadata(ctx, "object/"+protected.Binding, protected.Metadata)
	if e != nil {
		return h, nil, e
	}
	defer clear(plain)
	if fnruntime.ValidateJSON(plain, 8192) != nil {
		return h, nil, ErrIntegrity
	}
	decoder = json.NewDecoder(bytes.NewReader(plain))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&h) != nil {
		return h, nil, ErrIntegrity
	}
	canonical, _ = json.Marshal(h)
	spec, e := canonicalSpec(h.Object)
	if e != nil || spec != h.Object || !bytes.Equal(canonical, plain) || h.Version != 2 || len(h.NoncePrefix) != 8 || h.CreatedAt.IsZero() || h.CreatedAt.After(time.Now().Add(2*time.Second)) || h.Wrapped.KeyID == "" || len(h.Wrapped.KeyID) > 128 || protected.Binding != identity(h.Object) {
		return h, nil, ErrIntegrity
	}
	return h, outer, nil
}
func header(ctx context.Context, f *os.File, spec ObjectSpec, vault Vault) (manifest, []byte, cipher.AEAD, error) {
	h, b, e := readProtectedHeader(ctx, f, vault)
	if e != nil {
		return h, nil, nil, e
	}
	if h.Object != spec {
		return h, nil, nil, ErrIntegrity
	}
	key, e := vault.Unwrap(ctx, spec, h.Wrapped)
	if e != nil {
		return h, nil, nil, e
	}
	defer clear(key)
	if len(key) != 32 {
		return h, nil, nil, ErrIntegrity
	}
	block, e := aes.NewCipher(key)
	if e != nil {
		return h, nil, nil, ErrIntegrity
	}
	g, e := cipher.NewGCM(block)
	return h, b, g, e
}

// alias avoids shadowing the canonical metadata comparison local variable.
func canonicalSpec(spec ObjectSpec) (ObjectSpec, error) { return canonical(spec) }

type decryptReader struct {
	mu           sync.Mutex
	f            *os.File
	g            cipher.AEAD
	h            manifest
	header       []byte
	ctx          context.Context
	check        func() error
	release      func()
	timerStop    func() bool
	index        uint32
	total        int64
	buf          []byte
	offset       int
	done, closed bool
	hash         hashState
}
type hashState struct {
	sum interface {
		Write([]byte) (int, error)
		Sum([]byte) []byte
	}
}

func newDecrypt(ctx context.Context, f *os.File, spec ObjectSpec, v Vault, check func() error, release func()) (*decryptReader, error) {
	h, b, g, err := header(ctx, f, spec, v)
	if err != nil {
		return nil, err
	}
	r := &decryptReader{f: f, g: g, h: h, header: b, ctx: ctx, check: check, release: release}
	r.hash.sum = sha256.New()
	return r, nil
}
func (r *decryptReader) Read(out []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return 0, os.ErrClosed
	}
	if len(out) == 0 {
		return 0, nil
	}
	if r.ctx.Err() != nil {
		return 0, r.ctx.Err()
	}
	if r.check != nil {
		if err := r.check(); err != nil {
			return 0, err
		}
	}
	if r.offset < len(r.buf) {
		n := copy(out, r.buf[r.offset:])
		r.offset += n
		return n, nil
	}
	clear(r.buf)
	r.buf = nil
	r.offset = 0
	if r.done {
		return 0, io.EOF
	}
	var b [4]byte
	if _, err := io.ReadFull(r.f, b[:]); err != nil {
		return 0, ErrIntegrity
	}
	size := binary.BigEndian.Uint32(b[:])
	if size != 0 && size != chunkBytes || size != 0 && r.total >= r.h.Object.SizeBytes {
		return 0, ErrIntegrity
	}
	sealed := make([]byte, int(size)+r.g.Overhead())
	if _, err := io.ReadFull(r.f, sealed); err != nil {
		return 0, ErrIntegrity
	}
	plain, err := r.g.Open(nil, nonce(r.h.NoncePrefix, r.index), sealed, recordAAD(r.header, r.index, size))
	if err != nil {
		return 0, ErrIntegrity
	}
	r.index++
	if size == 0 {
		var extra [1]byte
		n, e := r.f.Read(extra[:])
		if n != 0 || e != io.EOF || r.total != r.h.Object.SizeBytes || hex.EncodeToString(r.hash.sum.Sum(nil)) != r.h.Object.SHA256 {
			return 0, ErrIntegrity
		}
		r.done = true
		return 0, io.EOF
	}
	logical := r.h.Object.SizeBytes - r.total
	if logical > chunkBytes {
		logical = chunkBytes
	}
	for _, b := range plain[int(logical):] {
		if b != 0 {
			clear(plain)
			return 0, ErrIntegrity
		}
	}
	r.total += logical
	r.hash.sum.Write(plain[:int(logical)])
	r.buf = plain[:int(logical)]
	n := copy(out, r.buf)
	r.offset = n
	return n, nil
}
func (r *decryptReader) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	clear(r.buf)
	r.buf = nil
	if r.timerStop != nil {
		r.timerStop()
	}
	e := r.f.Close()
	if r.release != nil {
		r.release()
	}
	return e
}

// verify consumes bounded authenticated plaintext only into a hash/discard, never
// a temporary plaintext file; callers seek and stream again after full verification.
func verify(ctx context.Context, f *os.File, spec ObjectSpec, v Vault) error {
	r, err := newDecrypt(ctx, f, spec, v, nil, nil)
	if err != nil {
		return err
	}
	_, err = io.Copy(io.Discard, r)
	clear(r.buf)
	return err
}

// Logical data stays under canonical kind caps. Physical holds include worst-case
// final64KiB padding, protected metadata/header and every authenticated record.
func cipherBound(s ObjectSpec) int64 {
	return s.SizeBytes + int64(chunkBytes) + 8192 + 12 + (s.SizeBytes/int64(chunkBytes)+2)*20
}
