package gateway

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"syscall"
	"time"
)

type Store struct {
	data, journal *os.Root
	options       Options
	host          Host
}

func privateRoot(path string) (*os.Root, string, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, "", ErrDenied
	}
	before, err := os.Lstat(path)
	if err != nil {
		return nil, "", err
	}
	if !before.IsDir() || before.Mode().Perm() != 0700 {
		return nil, "", ErrDenied
	}
	stat, ok := before.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != os.Geteuid() {
		return nil, "", ErrDenied
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, "", err
	}
	after, err := root.Stat(".")
	if err != nil || !os.SameFile(before, after) {
		root.Close()
		return nil, "", ErrDenied
	}
	// #nosec G115 -- non-negative OS values or device identity bits; bounds checked above
	fingerprint := digest([]byte(strconv.FormatUint(uint64(stat.Dev), 10) + ":" + strconv.FormatUint(uint64(stat.Ino), 10) + ":" + strconv.Itoa(int(stat.Uid))))
	return root, fingerprint, nil
}
func New(o Options) (*Store, error) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" || nilish(o.Policy) || len(o.PolicyKeys) == 0 || nilish(o.Vault) || nilish(o.Signer) || nilish(o.Quota) || nilish(o.JournalSigner) || len(o.JournalKeys) == 0 || len(o.SignerKeys) == 0 {
		return nil, ErrUnavailable
	}
	for _, keyset := range []map[string]ed25519.PublicKey{o.PolicyKeys, o.SignerKeys, o.JournalKeys} {
		for id, key := range keyset {
			if id == "" || len(id) > 128 || len(key) != ed25519.PublicKeySize {
				return nil, ErrUnavailable
			}
		}
	}
	o.PolicyKeys = cloneKeys(o.PolicyKeys)
	o.SignerKeys = cloneKeys(o.SignerKeys)
	o.JournalKeys = cloneKeys(o.JournalKeys)
	data, di, err := privateRoot(o.Directory)
	if err != nil {
		return nil, err
	}
	journal, ji, err := privateRoot(o.RevocationDirectory)
	if err != nil {
		data.Close()
		return nil, err
	}
	if di == ji || o.Directory == o.RevocationDirectory || inside(o.Directory, o.RevocationDirectory) || inside(o.RevocationDirectory, o.Directory) {
		data.Close()
		journal.Close()
		return nil, ErrDenied
	}
	return &Store{data: data, journal: journal, options: o, host: Host{runtime.GOOS, runtime.GOARCH, di, ji}}, nil
}
func inside(a, b string) bool {
	rel, err := filepath.Rel(a, b)
	return err == nil && rel != ".." && rel != "." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
func (s *Store) Close() error {
	e := s.data.Close()
	e2 := s.journal.Close()
	if e != nil {
		return e
	}
	return e2
}
func canonical(spec ObjectSpec) (ObjectSpec, error) {
	cap := int64(0)
	switch spec.Kind {
	case "source":
		cap = 10 << 20
	case "artifact":
		cap = 100 << 20
	case "input", "result":
		cap = 256 << 10
	case "log":
		cap = 64 << 10
	default:
		return spec, ErrDenied
	}
	if spec.ID == uuid.Nil || spec.ProjectID == uuid.Nil || spec.Environment != "development" && spec.Environment != "production" || !validDigest(spec.SHA256) || spec.SizeBytes < 0 || spec.SizeBytes > cap {
		return spec, ErrIntegrity
	}
	key := "private/" + spec.ProjectID.String() + "/" + spec.Environment + "/" + spec.Kind + "/" + spec.SHA256 + "/" + spec.ID.String()
	if spec.StorageKey != "" && spec.StorageKey != key {
		return spec, ErrDenied
	}
	spec.StorageKey = key
	return spec, nil
}
func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func identity(spec ObjectSpec) string {
	return digest([]byte(spec.ProjectID.String() + "/" + spec.Environment + "/" + spec.ID.String()))
}
func fileName(spec ObjectSpec) string { return identity(spec) + ".object" }
func regular(f *os.File) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || int(st.Uid) != os.Geteuid() || st.Nlink != 1 {
		return ErrDenied
	}
	return nil
}
func openRegular(root *os.Root, name string) (*os.File, error) {
	f, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	if err = regular(f); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
func syncDir(root *os.Root) error {
	d, e := root.Open(".")
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}
func (s *Store) lock(ctx context.Context, exclusive bool) (func(), error) {
	f, err := s.data.OpenFile("custody.lock", os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	if err = regular(f); err != nil {
		f.Close()
		return nil, err
	}
	mode := syscall.LOCK_SH
	if exclusive {
		mode = syscall.LOCK_EX
	}
	for {
		err = syscall.Flock(int(f.Fd()), mode|syscall.LOCK_NB)
		if err == nil {
			return func() { syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
		}
		if err != syscall.EWOULDBLOCK && err != syscall.EAGAIN {
			f.Close()
			return nil, err
		}
		select {
		case <-ctx.Done():
			f.Close()
			return nil, ctx.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
}
func (s *Store) authorize(ctx context.Context, op string, spec ObjectSpec) (PolicyClaim, error) {
	if op != "restore" && op != "restore-object" && op != "delete" && op != "revoke-project" {
		if _, err := s.data.Lstat(".restore-incomplete"); err == nil {
			return PolicyClaim{}, ErrUnavailable
		} else if !isMissing(err) {
			return PolicyClaim{}, ErrUnavailable
		}
	}
	if !validRoot(s.data, s.host.DataRoot) || !validRoot(s.journal, s.host.JournalRoot) {
		return PolicyClaim{}, ErrDenied
	}
	var claim PolicyClaim
	if ctx.Err() != nil {
		return claim, ctx.Err()
	}
	signed, err := s.options.Policy.Attest(ctx, op, spec, s.host)
	if err != nil || verifySigned(signed, s.options.PolicyKeys, "superso.functions.private-object-policy/1") != nil {
		return claim, ErrUnavailable
	}
	if fnruntime.ValidateJSON(signed.Payload, 16<<10) != nil {
		return claim, ErrDenied
	}
	dec := json.NewDecoder(bytes.NewReader(signed.Payload))
	dec.DisallowUnknownFields()
	if dec.Decode(&claim) != nil {
		return claim, ErrDenied
	}
	canonical, _ := json.Marshal(claim)
	now := time.Now()
	if !bytes.Equal(canonical, signed.Payload) || claim.Host != s.host || claim.Operation != op || claim.ObjectSHA256 != digest(jsonBinding(spec)) || !validDigest(claim.EvidenceSHA256) || claim.IssuedAt.After(now.Add(2*time.Second)) || !claim.ExpiresAt.After(now) || claim.ExpiresAt.Sub(claim.IssuedAt) > time.Minute || claim.MaxStoredBytes < 1 || claim.MinFreeBytes < 1 || claim.MaxObjects < 1 || claim.MaxObjects > 10000 {
		return claim, ErrDenied
	}
	return claim, nil
}
func (s *Store) capacity(claim PolicyClaim, extra int64) error {
	dir, err := s.data.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	var total int64
	objects := 0
	entries := 0
	for {
		files, err := dir.Readdir(128)
		for _, f := range files {
			if !f.Mode().IsRegular() || f.Mode().Perm() != 0600 {
				return ErrDenied
			}
			if f.Name() == "custody.lock" {
				continue
			}
			entries++
			if entries > claim.MaxObjects+16 {
				return ErrQuota
			}
			if strings.HasSuffix(f.Name(), ".object") {
				objects++
			}
			if objects > claim.MaxObjects || f.Size() < 0 || f.Size() > claim.MaxStoredBytes-total {
				return ErrQuota
			}
			total += f.Size()
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	if extra < 0 || total > claim.MaxStoredBytes || extra > claim.MaxStoredBytes-total || objects >= claim.MaxObjects {
		return ErrQuota
	}
	var fs syscall.Statfs_t
	if err = syscall.Fstatfs(int(dir.Fd()), &fs); err != nil {
		return err
	}
	if fs.Bsize <= 0 {
		return ErrQuota
	}
	blocks := uint64(fs.Bavail)
	blockSize := uint64(fs.Bsize)
	if blocks > ^uint64(0)/blockSize {
		return ErrQuota
	}
	free := blocks * blockSize
	// #nosec G115 -- non-negative OS values or device identity bits; bounds checked above
	if uint64(extra) > free || uint64(claim.MinFreeBytes) > free-uint64(extra) {
		return ErrQuota
	}
	return nil
}
func durableFile(root *os.Root, name string, data []byte) error {
	temp := ".tmp-" + uuid.NewString()
	f, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(temp)
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = root.Link(temp, name); err != nil {
		return err
	}
	if err = root.Remove(temp); err != nil {
		return err
	}
	return syncDir(root)
}
func isMissing(err error) bool { return errors.Is(err, os.ErrNotExist) }

func nilish(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return r.IsNil()
	}
	return false
}
func cloneKeys(keys map[string]ed25519.PublicKey) map[string]ed25519.PublicKey {
	out := map[string]ed25519.PublicKey{}
	for id, k := range keys {
		out[id] = append(ed25519.PublicKey{}, k...)
	}
	return out
}
func validRoot(root *os.Root, want string) bool {
	info, e := root.Stat(".")
	if e != nil || !info.IsDir() || info.Mode().Perm() != 0700 {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(st.Uid) != os.Geteuid() {
		return false
	}
	// #nosec G115 -- non-negative OS values or device identity bits; bounds checked above
	return digest([]byte(strconv.FormatUint(uint64(st.Dev), 10)+":"+strconv.FormatUint(uint64(st.Ino), 10)+":"+strconv.Itoa(int(st.Uid)))) == want
}
